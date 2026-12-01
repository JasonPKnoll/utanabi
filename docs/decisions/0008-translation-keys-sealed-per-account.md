---
status: accepted
date: 2026-12-01
---

# Seal translation keys on the server, and never show an account's own key to anyone

## Context and problem statement

Line translations can use a paid service (DeepL, Claude, OpenAI, and others). On a server, an admin may set a key
for everyone, and each person may bring their own key. Keys must not be readable by other people, admins included,
nor from a copy of the database.

## Decision drivers

- An admin must not see another person's key.
- A leaked database must not leak keys.
- The server still has to use the key, so it can't be hashed.

## Considered options

- Seal each key with AES-256-GCM under the server's own key in `secret.key`, tied to its name and owner, and never
  return it to the frontend
- Hash the keys
- Keep keys in the browser only

## Decision outcome

Chosen option: seal them. Hashing would make a key unusable, and a key kept in the browser would have to travel with
every request. The server's `secret.key` is made on first start, readable only by its owner, and can live outside the
data folder (`secret_key_path`), so a backup of the data alone opens nothing.

### Consequences

- Good: a person's key is usable only for their own translations, and nobody can read it back.
- Bad: losing `secret.key` means re-entering every key. Spending limits are set at each provider; the app can't
  enforce them.

### Confirmation

The secretbox and translations tests, and `docs/security.md`.

## More information

Recorded after the fact, on 2026-12-01, from the code and its docs as they stood then.
