package access

// Level says how much a user may do. Pages go from None to Full. Fields,
// sections and buttons go from Hidden to Edit.
type Level string

const (
	None   Level = "none"
	Hidden Level = "hidden"
	Read   Level = "read"
	Edit   Level = "edit"
	Full   Level = "full"
)

var (
	PageLevels    = []Level{None, Read, Edit, Full}
	ElementLevels = []Level{Hidden, Read, Edit}
)

func (l Level) rank() int {
	switch l {
	case Read:
		return 1
	case Edit:
		return 2
	case Full:
		return 3
	}

	return 0
}

func (l Level) Allows(needed Level) bool {
	return l.rank() >= needed.rank()
}

func highest(a, b Level) Level {
	if b.rank() > a.rank() {
		return b
	}

	return a
}

func lowest(a, b Level) Level {
	if b.rank() < a.rank() {
		return b
	}

	return a
}
