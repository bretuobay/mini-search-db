Below is a **byte-level file format spec sheet** for MiniSearchDB v0.1. It’s designed to be:

- dead simple to implement in Go/Rust/Java/Python
- friendly to append-only + immutable segments
- explicit about **endianness**, **varints**, and **checksums**

I’m going to standardize on:

- **Fixed-width integers:** **Little-endian**
- **Varints:** **Unsigned LEB128** (same as Go `binary.PutUvarint` / `Uvarint`)
- **Strings/bytes:** length-prefixed
- **Checksums:** optional in v0.1 (recommended in v0.2)

---

# MiniSearchDB File Format Spec Sheet v0.1

## Common definitions

### Endianness

All fixed-width multi-byte integers are **Little Endian**.

### Unsigned Varint (uvarint)

Encoding: **unsigned LEB128**.

- Each byte: low 7 bits payload, MSB=1 means “more bytes follow”.
- Example:
  - `0` → `00`
  - `1` → `01`
  - `127` → `7f`
  - `128` → `80 01`
  - `300` → `ac 02`

### Length-prefixed bytes (LPBytes)

```
LPBytes := uvarint(len) || raw bytes
```

### Length-prefixed UTF-8 string (LPString)

Same as LPBytes; bytes are UTF-8.

### Magic bytes

All binary files start with an 8-byte ASCII magic.

### File header template (where used)

```
magic[8] || version_u32 || flags_u32
```

- `version_u32` little-endian
- `flags_u32` little-endian (0 for now)

---

## Directory layout (segment)

```
seg_000001/
  meta.json                (UTF-8 JSON, not binary)
  dict.bin                 (term dictionary)
  postings.bin             (postings lists blob)
  docstats.bin             (docID + doclen table)
  stored.bin               (optional)
  deletes.bitset           (optional)
  fields_kv.bin            (optional)
  fields_num.bin           (optional)
  trigrams.bin             (optional)
```

---

# 1) dict.bin — Term dictionary

### Purpose

Maps each term to its postings list location in `postings.bin`, plus df.

### Header

```
offset  size  type        name
0x00    8     bytes       magic = "MSDBDICT"
0x08    4     u32 LE      version = 1
0x0C    4     u32 LE      flags = 0
0x10    4     u32 LE      term_count
0x14    4     u32 LE      reserved (0)
0x18    ...   entries     repeated term_count times
```

### Entry format (repeated)

```
term_len_u16 LE
term_bytes[term_len]
postings_offset_u64 LE     // byte offset into postings.bin
postings_len_u32 LE        // byte length of this postings list blob
df_u32 LE                  // document frequency (live docs not accounting deletes in v0.1)
```

#### Notes

- Entries MUST be sorted by `term_bytes` lexicographically (byte order).
- Reader can binary search by scanning entries; for speed you may build an in-memory map on open.

### Example (hex)

Suppose:

- term_count = 1
- term = "bike"
- postings_offset = 0x0000000000000020 (32)
- postings_len = 0x00000010 (16)
- df = 2

Hex (spaces added):

```
4d 53 44 42 44 49 43 54   // "MSDBDICT"
01 00 00 00               // version=1
00 00 00 00               // flags=0
01 00 00 00               // term_count=1
00 00 00 00               // reserved

04 00                     // term_len=4 (u16 LE)
62 69 6b 65               // "bike"
20 00 00 00 00 00 00 00   // postings_offset=32 (u64 LE)
10 00 00 00               // postings_len=16 (u32 LE)
02 00 00 00               // df=2 (u32 LE)
```

---

# 2) postings.bin — Postings blob

### Purpose

Stores postings lists for terms. `dict.bin` points into this file.

### Header

```
magic[8] = "MSDBPOST"
version_u32 LE = 1
flags_u32 LE = 0
reserved_u64 LE = 0
then: postings data (raw blobs)
```

### Postings list blob format (pointed to by dict entry)

```
doc_count_u32 LE
then doc_count repetitions:
  doc_delta_uvarint
  tf_uvarint
```

Where:

- docIDs in a postings list are strictly increasing.
- `doc_delta = docID[i] - docID[i-1]` (with docID[-1] defined as 0)

### Example postings list hex

Two docs: docIDs `[10, 25]` with tfs `[3, 1]`

- doc_count = 2 → `02 00 00 00`
- doc_delta1 = 10 → `0a`
- tf1 = 3 → `03`
- doc_delta2 = 15 → `0f` (25-10)
- tf2 = 1 → `01`

Blob:

```
02 00 00 00  0a 03  0f 01
```

If `dict.bin` says this blob length is 8 bytes, it matches exactly.

---

# 3) docstats.bin — Document stats table

### Purpose

Maps doc ordinal to docID + doc length (`dl`) for BM25.

### Header

```
magic[8] = "MSDBSTAT"
version_u32 LE = 1
flags_u32 LE = 0
doc_count_u32 LE
reserved_u32 LE = 0
then: doc_count entries
```

### Entry format

```
doc_id_u64 LE
doc_len_u32 LE         // total tokens (or weighted tokens) used in BM25 dl
reserved_u32 LE = 0
```

### Example

Two docs:

- (docID=10, dl=120)
- (docID=25, dl=80)

Hex:

```
4d 53 44 42 53 54 41 54   // "MSDBSTAT"
01 00 00 00               // version
00 00 00 00               // flags
02 00 00 00               // doc_count=2
00 00 00 00               // reserved

0a 00 00 00 00 00 00 00   // docID=10
78 00 00 00               // dl=120
00 00 00 00               // reserved

19 00 00 00 00 00 00 00   // docID=25
50 00 00 00               // dl=80
00 00 00 00               // reserved
```

---

# 4) deletes.bitset (optional)

### Purpose

Marks deleted docs within the segment by **ordinal** (index in docstats table).

### Format

No header for v0.1 (simple), just raw bytes:

- length = `ceil(doc_count / 8)`
- bit i (LSB-first within a byte) corresponds to doc ordinal i
- 1 = deleted, 0 = live

Example: doc_count=10, delete ordinals 0 and 9

- byte0 covers ordinals 0..7: set bit0 → `00000001` → `01`
- byte1 covers ordinals 8..15: set bit1 (ordinal 9 is bit1) → `00000010` → `02`
  File bytes:

```
01 02
```

---

# 5) stored.bin (optional)

### Purpose

Store payloads for retrieval (JSON or selected fields). If you already have a main DB, you can omit this file entirely.

### Header

```
magic[8] = "MSDBSTOR"
version_u32 LE = 1
flags_u32 LE = 0
reserved_u64 LE = 0
then: records appended
```

### Record format (append-only)

```
doc_id_u64 LE
payload_len_uvarint
payload_bytes[payload_len]
```

Example: docID=10 payload="hello" (5 bytes)

```
0a 00 00 00 00 00 00 00   // docID
05                        // len=5 (uvarint)
68 65 6c 6c 6f            // "hello"
```

---

# 6) fields_kv.bin (optional, fixed-schema v0.1)

### Purpose

Fast keyword equality filters (category, seller_id, etc.) with minimal complexity.

### Schema model

In v0.1, keyword fields are defined in schema/config and encoded as fixed columns.
Each doc stores:

- `field_count_u16`
- repeated:
  - `field_id_u16`
  - `value_id_u32`

You maintain a separate in-memory dictionary mapping value strings → value_id for each field at index time. (Persist that dictionary later; for learning it can live in `meta.json`.)

### Header

```
magic[8] = "MSDBKVAL"
version_u32 LE = 1
flags_u32 LE = 0
doc_count_u32 LE
reserved_u32 LE = 0
then doc_count rows aligned with docstats ordinal order
```

### Row format (per doc ordinal)

```
field_count_u16 LE
reserved_u16 LE = 0
then field_count entries:
  field_id_u16 LE
  reserved_u16 LE = 0
  value_id_u32 LE
```

---

# 7) fields_num.bin (optional, fixed-schema v0.1)

### Purpose

Numeric range filters.

### Header

```
magic[8] = "MSDBNUMF"
version_u32 LE = 1
flags_u32 LE = 0
doc_count_u32 LE
num_field_count_u32 LE
then: num_field_count field descriptors
then: doc_count rows in ordinal order
```

### Field descriptor

```
field_id_u16 LE
field_type_u16 LE   // 1=int64, 2=float64
reserved_u32 LE = 0
```

### Row format

For each doc:

- values for all numeric fields in descriptor order
- stored as fixed-width:
  - int64 LE or float64 LE (IEEE 754)

---

# 8) trigrams.bin (optional) — Fuzzy matching index

### Purpose

Map trigram → candidate termIDs within the segment.

### Concept

- Each term in `dict.bin` has an implicit `term_id` = its entry index (0..term_count-1).
- Build trigram postings over term_ids.

### Header

```
magic[8] = "MSDBTRIG"
version_u32 LE = 1
flags_u32 LE = 0
trigram_count_u32 LE
reserved_u32 LE = 0
then trigram dictionary entries (sorted by trigram bytes)
then trigram_postings blob region
```

### Trigram dict entry (repeated trigram_count times)

```
trigram_bytes[3]        // exactly 3 bytes (ASCII/UTF-8 bytes from normalized term, padded with ^ and $)
reserved_u8             // =0 for alignment
postings_offset_u64 LE  // offset from start of trigram_postings region
postings_len_u32 LE
term_df_u32 LE          // number of termIDs in this trigram list
```

### Trigram postings list blob

```
term_count_u32 LE
then term_count repetitions:
  term_id_delta_uvarint
```

(term_ids sorted ascending, delta encoded)

### Example: trigram “^bi”

If candidate term_ids are [2, 9, 10]:

- term_count=3
- deltas: 2, 7, 1 → `02 07 01`

Blob:

```
03 00 00 00  02 07 01
```

---

# Manifest commit format (manifest.json)

Not binary (intentionally). Required fields:

- version
- list of segment directory names
- global stats: doc_count_live, total_doc_len (recommended), avgdl derived

Atomicity:

- write `manifest.json.tmp`
- fsync
- rename to `manifest.json`

---

## Example: Minimal working segment (sanity)

A minimal segment without stored fields, filters, or trigram:

- dict.bin: terms
- postings.bin: postings
- docstats.bin: doc lengths
- meta.json: boosts + totals

That’s enough to support BM25 search and topK.

---

## Compatibility / Versioning rules

- Any file with mismatched magic MUST be rejected.
- Higher version than supported MUST be rejected (or “best effort” behind a flag).
- Unknown flags MUST be rejected in v0.1.

---

If you want, next I can generate a **tiny reference segment** (with 2–3 docs) and provide a complete “hexdump walkthrough” of each file so you can validate your parser against known bytes.
