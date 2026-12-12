# Datasets

A [dataset](glossary.md#dataset) is a named list of domains or IP ranges, read from a file once and looked up by routing and DNS rules. It holds values only; what to do with them is in the rules. `core/route/dataset` loads them and `core/route/dataset/geodata` decodes V2Ray's `geosite.dat` and `geoip.dat` with the standard library.

## Loading

The [builder](builder-and-startup.md) calls `LoadDatasets` early in `BuildRouting`, before the resolver and outbounds, because routing and DNS rules refer to datasets by tag. `dataset.LoadAll` returns one `*Dataset` per tag and one error per declaration (nil where it loaded), so each failure is reported where declared:

1. **Read.** `os.ReadFile` once per file, even when several datasets name it (one `geosite.dat` holds many categories).
2. **Decode.** `decode` checks the format (only `geodata`) and kind (`domain` or `ip`), then asks `geodata` for the category. Only a domain dataset may name an `attribute`.
3. **Matcher.** A domain dataset becomes a `match.DomainMatcher`, an IP dataset a `match.PrefixMatcher`, the structures rules use ([Router](router.md#matching-structures)).

`dataset.Joined` combines the errors, naming each dataset by tag. A `Dataset` is immutable and shared by every rule naming it.

## The geodata files

Both are protobuf lists of entries, each a category code with domains or CIDRs. `geodata` reads the wire format directly, with no generated code or protobuf dependency, slicing the message without copying.

- **Domains.** The entry type picks the matcher: substring is a keyword, regex is compiled, `domain` is a suffix, `full` is exact. An attribute filter keeps only entries carrying it (case-insensitive).
- **IP ranges.** Address plus prefix length, read as `netip.Prefix`.
- **Wrong kind.** The decoder recognises a file of the other kind by its field types: "the file holds IP ranges, but kind is `domain`".
- **Missing category:** `ErrCategoryNotFound`. A malformed file's error says where.

`apranik check` reads the files (`config.CheckDatasets`) and `run` reads them again (PROVISIONAL, in the performance guide). Remote datasets and other formats come later; source and format are separate fields so they can.

## Source

- [core/route/dataset](https://github.com/we-apranik/apranik/tree/main/core/route/dataset): `dataset.go`
- [core/route/dataset/geodata](https://github.com/we-apranik/apranik/tree/main/core/route/dataset/geodata): `geodata.go`, `wire.go`, and `geodatatest` for test files

## Rules and checklist

- Values, never rules. Immutable once loaded. Standard library only.
- A file is read once however many datasets use it.
- Every failure names the dataset by tag.
- A new format is a case in `decode` and a package beside `geodata`; keep source and format separate.
- A new kind of value needs a matcher in `match` and a field the router can compile.
- A new category type gets a `geodatatest` helper.
