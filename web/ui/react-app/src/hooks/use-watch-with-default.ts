import { useWatch } from 'react-hook-form';
import {
	type NullString,
	resolveNullString,
} from '@/utils/api/types/config-edit/shared/null-string';

/**
 * Watches a form field whose value may be `nullString` (use the default), e.g. a select with a
 * '(default)' option, and returns the value in effect.
 *
 * @param name - The name of the field in the form.
 * @param defaultValue - The value `nullString` stands in for.
 * @returns The field's value, or `defaultValue` when the field is empty.
 */
export const useWatchWithDefault = <T extends string>(
	name: string,
	defaultValue?: T | NullString | null,
): T | undefined =>
	resolveNullString(
		useWatch({ name }) as T | NullString | null | undefined,
		defaultValue,
	);
