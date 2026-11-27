import { z } from 'zod';

/* Value representing a null value for selects using their default value. */
export const nullString = '';

/* Null value for selects using their default value. */
export type NullString = typeof nullString;

/* A discriminated union whose `type` may also be `nullString` (use the default type). */
export type WithDefaultType<T extends { type: string }> = T extends unknown
	? { [K in keyof T]: K extends 'type' ? T[K] | NullString : T[K] }
	: never;

/**
 * Resolves a select value that may be `nullString` (use the default) to the value in effect.
 *
 * @param value - The select value.
 * @param defaultValue - The value `nullString` stands in for.
 * @returns `value`, or `defaultValue` when `value` is empty.
 */
export const resolveNullString = <T extends string>(
	value: T | NullString | null | undefined,
	defaultValue?: T | NullString | null,
): T | undefined => (value || defaultValue || undefined) as T | undefined;

/**
 * A discriminator literal for `value`, that also accepts `nullString` when `value` is the default.
 *
 * Only one member of a discriminated union may accept `nullString`, so only the default does.
 *
 * @param value - The discriminator value.
 * @param defaultValue - The default discriminator value.
 */
export const literalOrDefault = <T extends string>(
	value: T,
	defaultValue?: string | null,
) =>
	value === defaultValue ? z.literal([value, nullString]) : z.literal([value]);
