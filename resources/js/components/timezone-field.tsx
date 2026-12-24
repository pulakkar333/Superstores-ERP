import type { SelectHTMLAttributes } from 'react';
import { SelectField } from '@/components/field';

const zones = Intl.supportedValuesOf('timeZone');

interface TimezoneFieldProps extends SelectHTMLAttributes<HTMLSelectElement> {
    error?: string;
    current: string;
}

export function TimezoneField({ error, current, ...props }: TimezoneFieldProps) {
    return (
        <SelectField
            label="Timezone"
            required
            hint="Access dates and billing days start at midnight here."
            error={error}
            {...props}
        >
            {(zones.includes(current) ? zones : [current, ...zones]).map((zone) => (
                <option key={zone}>{zone}</option>
            ))}
        </SelectField>
    );
}
