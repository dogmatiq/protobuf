import { create } from "@bufbuild/protobuf";
import { UUIDSchema } from "../uuidpb/uuid_pb.js";
import { uuidToString, validateUUID } from "../uuidpb/uuid.js";
import type { Identity } from "./identity_pb.js";

/**
 * The maximum length of an identity name, in bytes, when encoded as UTF-8.
 */
const MAX_IDENTITY_NAME_LENGTH = 255;

/**
 * Throws an error if x is invalid.
 *
 * The name must be between 1 and 255 bytes of valid UTF-8, start with a
 * letter, and contain only printable, non-whitespace characters. See ADR-20
 * and ADR-40 in the Dogma repository.
 *
 * The key must be a valid version 4 or 5 UUID.
 */
export function validateIdentity(x: Identity): void {
  try {
    validateName(x.name);
  } catch (cause) {
    throw new Error(`invalid name: ${(cause as Error).message}`, { cause });
  }

  try {
    validateUUID(x.key ?? create(UUIDSchema));
  } catch (cause) {
    throw new Error(`invalid key: ${(cause as Error).message}`, { cause });
  }
}

// A lone UTF-16 surrogate, which has no UTF-8 encoding.
const LONE_SURROGATE = /\p{Surrogate}/u;

// A string that starts with a letter, as defined by Go's unicode.IsLetter().
const STARTS_WITH_LETTER = /^\p{Letter}/u;

// A string that contains only printable, non-whitespace characters, as defined
// by Go's unicode.IsPrint() and unicode.IsSpace().
const PRINTABLE = /^[\p{Letter}\p{Mark}\p{Number}\p{Punctuation}\p{Symbol}]*$/u;

function validateName(n: string): void {
  const size = new TextEncoder().encode(n).length;
  if (size === 0 || size > MAX_IDENTITY_NAME_LENGTH) {
    throw new Error(`must be between 1 and ${MAX_IDENTITY_NAME_LENGTH} bytes`);
  }

  if (LONE_SURROGATE.test(n)) {
    throw new Error("must be valid UTF-8");
  }

  if (!STARTS_WITH_LETTER.test(n)) {
    throw new Error("must start with a letter");
  }

  if (!PRINTABLE.test(n)) {
    throw new Error("must contain only printable, non-whitespace characters");
  }
}

/**
 * Returns a human-readable representation of an identity, in the form
 * "<key> <name>".
 */
export function identityToString(x: Identity): string {
  return `${uuidToString(x.key ?? create(UUIDSchema))} ${x.name || "?"}`;
}
