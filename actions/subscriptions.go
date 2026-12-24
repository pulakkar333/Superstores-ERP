package actions

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/hex"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/audit"
	"app/models"
)

type BillingInput struct {
	Enabled     bool
	TrialEndsOn *date.Date
}

// UpdateBilling turns billing on or off and sets the end of the trial.
func UpdateBilling(ctx context.Context, company *models.Company, input BillingInput) error {
	if company.IsSystem {
		return refuse("The system company isn't billed.")
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		before := db.Values{"billing_enabled": company.BillingEnabled, "trial_ends_on": company.TrialEndsOn}
		after := db.Values{"billing_enabled": input.Enabled, "trial_ends_on": input.TrialEndsOn}
		changes := audit.Diff(before, after)
		if err := model.Update(ctx, company, after); err != nil {
			return err
		}

		return recordChanges(ctx, "subscription.updated", company, companySubject(company), changes)
	})
}

type PaymentInput struct {
	Plan     string
	Amount   numeric.Decimal
	StartsOn date.Date
	EndsOn   date.Date
	Note     *string
	// WithToken holds the payment back until the company enters its token.
	WithToken bool
}

// RecordPayment adds a paid period. With a token, it returns the token, which is
// stored only as a hash and can't be shown again.
func RecordPayment(ctx context.Context, company *models.Company, input PaymentInput) (models.SubscriptionPayment, string, error) {
	payment := models.SubscriptionPayment{
		CompanyID: company.ID,
		Plan:      input.Plan,
		Amount:    input.Amount,
		StartsOn:  input.StartsOn,
		EndsOn:    input.EndsOn,
		Note:      input.Note,
		Status:    models.ActivePayment,
	}
	if company.IsSystem {
		return payment, "", refuse("The system company isn't billed.")
	}

	var token string
	if input.WithToken {
		token = newToken()
		payment.Status = models.PendingPayment
		payment.TokenHash = new(hashToken(token))
	} else {
		payment.ActivatedAt = new(date.Now(ctx))
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &payment); err != nil {
			return err
		}

		return audit.Record(ctx, audit.Entry{
			Action:  "payment.recorded",
			Company: company,
			Subject: paymentSubject(&payment),
			Changes: audit.Created(auditedPayment(&payment)),
		})
	})

	return payment, token, err
}

// ReissueToken replaces the token of a payment that still waits for it.
func ReissueToken(ctx context.Context, company *models.Company, payment *models.SubscriptionPayment) (string, error) {
	token := newToken()

	return token, db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := lockPayment(ctx, company, payment.ID)
		if err != nil {
			return err
		}
		if locked.Status != models.PendingPayment {
			return refuse("This payment isn't waiting for a token.")
		}
		if err := model.Update(ctx, &locked, db.Values{"token_hash": hashToken(token)}); err != nil {
			return err
		}

		return audit.Record(ctx, audit.Entry{Action: "payment.token_reissued", Company: company, Subject: paymentSubject(&locked)})
	})
}

// VoidPayment takes a payment out of the subscription but keeps it in the
// history.
func VoidPayment(ctx context.Context, company *models.Company, payment *models.SubscriptionPayment) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := lockPayment(ctx, company, payment.ID)
		if err != nil {
			return err
		}

		return setPaymentStatus(ctx, company, &locked, "payment.voided", db.Values{"status": models.VoidPayment, "token_hash": nil})
	})
}

// RedeemToken makes the payment that a token belongs to count. A token works
// once, and only for its own company.
func RedeemToken(ctx context.Context, company *models.Company, token string) (models.SubscriptionPayment, error) {
	var payment models.SubscriptionPayment

	found := false
	err := db.Transaction(ctx, func(ctx context.Context) error {
		waiting, err := model.Query[models.SubscriptionPayment]().
			WhereEq("company_id", company.ID).
			WhereEq("status", models.PendingPayment).
			WhereEq("token_hash", hashToken(token)).
			LockForUpdate().
			Get(ctx)
		if err != nil {
			return err
		}
		if len(waiting) == 0 {
			return audit.Record(ctx, audit.Entry{Action: "payment.token_refused", Company: company, Subject: companySubject(company)})
		}

		payment, found = waiting[0], true

		return setPaymentStatus(ctx, company, &payment, "payment.token_redeemed", db.Values{
			"status": models.ActivePayment, "token_hash": nil, "activated_at": date.Now(ctx),
		})
	})
	if err == nil && !found {
		err = invalid("token", "This token isn't valid. Check it for typing mistakes, or ask for a new one.")
	}

	return payment, err
}

func setPaymentStatus(ctx context.Context, company *models.Company, payment *models.SubscriptionPayment, action string, values db.Values) error {
	changes := audit.Diff(db.Values{"status": payment.Status}, db.Values{"status": values["status"]})
	if err := model.Update(ctx, payment, values); err != nil {
		return err
	}

	return recordChanges(ctx, action, company, paymentSubject(payment), changes)
}

func lockPayment(ctx context.Context, company *models.Company, id int64) (models.SubscriptionPayment, error) {
	return model.Query[models.SubscriptionPayment]().WhereEq("company_id", company.ID).LockForUpdate().Find(ctx, id)
}

// tokens leaves out letters and digits that look alike.
var tokens = base32.NewEncoding("ABCDEFGHJKLMNPQRSTUVWXYZ23456789").WithPadding(base32.NoPadding)

// newToken makes 128 random bits readable in groups of four.
func newToken() string {
	bits := make([]byte, 16)
	rand.Read(bits)

	groups := []string{}
	for group := range slices.Chunk([]byte(tokens.EncodeToString(bits)), 4) {
		groups = append(groups, string(group))
	}

	return strings.Join(groups, "-")
}

// hashToken ignores how a person groups the letters. A token has enough random
// bits that a plain hash can't be reversed.
func hashToken(token string) string {
	plain := strings.Map(func(letter rune) rune {
		if letter == '-' || letter == ' ' {
			return -1
		}

		return letter
	}, strings.ToUpper(token))
	sum := sha256.Sum256([]byte(plain))

	return hex.EncodeToString(sum[:])
}

func paymentSubject(payment *models.SubscriptionPayment) audit.Subject {
	name := payment.Plan + ", " + payment.StartsOn.String() + " to " + payment.EndsOn.String()

	return audit.Subject{Type: "payment", ID: payment.ID, Name: name}
}

func auditedPayment(payment *models.SubscriptionPayment) db.Values {
	return db.Values{
		"plan":      payment.Plan,
		"amount":    payment.Amount.String(),
		"starts_on": payment.StartsOn,
		"ends_on":   payment.EndsOn,
		"note":      payment.Note,
		"status":    payment.Status,
	}
}
