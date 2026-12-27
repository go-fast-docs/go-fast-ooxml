# Encrypted files

A file encrypted with a password is opened with `Options.Password`:

```go
doc, err := gofastooxml.ExtractFile(ctx, "accounts.xlsx", &gofastcore.Options{Password: "..."})
```

Both ways Office has of encrypting with a password are read: the one of
Office 2007 ("standard": AES, SHA-1), which LibreOffice still writes, and
the one of Office 2010 and later ("agile": AES-128, 192 or 256 with SHA-1,
SHA-256, SHA-384, SHA-512 or MD5). The document is the one the file would give
unencrypted, with `Metadata.Encrypted` set and an `input.decrypted`
warning that names the scheme and what opened it.

- **The password is verified before anything is decrypted.** Without one
  the error is `ErrPasswordRequired`; with one that does not open the file,
  `ErrWrongPassword`.
- **Excel's own password is tried without being asked for.** A workbook
  that is protected, but has no password to open it, is encrypted by Excel
  with a fixed password that Excel itself tries silently. Such a file
  opens with no password given, and the warning says that is how.
  `Metadata.Encrypted` is set all the same: it says what the file was,
  not who supplied the password.
- **Nothing is held decrypted.** The package is decrypted piece by piece
  as the parts are read, also from several workers at once.
- **A file that was changed after it was encrypted says so.** The agile
  scheme stores a keyed hash of the encrypted file; where it does not
  match, the document carries `ooxml.integrity_mismatch`, and is extracted
  all the same.
- **What a wrong guess costs is the file's to say**, as rounds of hashing:
  Office writes 100,000, about a hundredth of a second. `Extractor.MaxSpinCount`
  bounds it (a million by default); a file that asks for more is refused
  with `ErrLimitExceeded`. The check stops when the context is cancelled.
- An encrypted file embedded in a document is opened with the same
  password; if that does not open it, it is listed with `child.encrypted`.
  A document and everything embedded in it share one allowance for
  password checks, ten times `MaxSpinCount`, so that a document with
  thousands of encrypted attachments cannot cost thousands of checks; past
  it, further encrypted files are listed with `child.failed` and the
  reason.

**Encrypted for a certificate.** The agile scheme can encrypt the file's
key for certificates as well as for the password: whoever has the private
key of one opens the file without the password. Such a file is opened with
the key in `Options.Keys`, a `crypto.Decrypter`, so the key may be kept in
hardware or in another process:

```go
doc, err := gofastooxml.ExtractFile(ctx, "board.docx", &gofastcore.Options{Keys: []crypto.Decrypter{rsaKey}})
```

- A key is tried on the certificates whose public key is its own, and the
  file's verifier for the certificate is checked before anything is
  decrypted. The keys are RSA, the only kind the scheme uses. A key costs
  no rounds of hashing, and is tried before any password.
- The `input.decrypted` warning names the certificate that opened the
  file. Opened with the password, it says what certificates the key is also
  encrypted for.
- Opened with neither, the error wraps `ErrKeyRequired`, beside
  `ErrPasswordRequired` or `ErrWrongPassword` when the file can also be
  opened with a password, as the specification requires of every file. The
  message names the certificates (at most three).
- No file encrypted for a certificate by Office was at hand. The reader
  follows the published specification ([MS-OFFCRYPTO] 2.3.4.10), and is
  tested against an encryptor written for the tests from the same text.
  The specification does not say how the key is padded for RSA: PKCS #1
  v1.5, which Office's cryptographic interface gives by default, is tried
  first, then OAEP; the verifier decides. A mistake in this reading shows
  as a refusal, never as wrong text, because the verifier and the
  integrity check both fail on a wrong key.

**Not read:** files protected by rights management, ciphers other than
AES, and the legacy binary formats
(`.doc`, `.xls`, `.ppt`), which share the container of encrypted files:
each is refused with `ErrUnsupported` and a message that says which it is.
A file protected by rights management cannot be read here at all: its key
is in a licence that a rights-management server issues to the people the
document names, and this library contacts no server. The message says so,
and an embedded one is listed with `child.unsupported` and the same
message.
