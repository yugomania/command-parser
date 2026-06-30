# Config Parser

A simple Go program that parses key-value configuration lines into a formatted, readable output.

## Objective

Parse simple `key = value` style config lines and format them into a clean, capitalized output.

**Input:**
```
hos = localhost
port=8080
debug = true
```

**Output:**
```
Host: localhost
Port: 8080
Debug: true
```

## How It Works

Each line is processed through a small pipeline:

```
line → split by "=" → trim spaces from key & value → capitalize key → format as "Key: value"
```

### Step-by-step breakdown

1. **Split by `=`** — `strings.Split(line, "=")` breaks `"port=8080"` into `["port", "8080"]`.
2. **Trim whitespace** — config lines may have inconsistent spacing around `=` (e.g. `"hos = localhost"` vs `"port=8080"`). `strings.TrimSpace` removes leading/trailing spaces from both the key and value so they're clean before formatting.
3. **Capitalize the key** — the first letter of the key is uppercased using string slicing, same technique used in the Markdown Formatter project.
4. **Format the result** — the capitalized key and trimmed value are combined into `"Key: value"`.

### Why `TrimSpace` matters

Without trimming, splitting `"hos = localhost"` by `"="` produces `["hos ", " localhost"]` — note the stray spaces attached to each piece. Left untrimmed, this leads to messy output like `Hos : localhost`. Trimming first guarantees clean formatting regardless of how the original line was spaced.

| Without TrimSpace | With TrimSpace |
|---|---|
| `"hos "` | `"hos"` |
| `" localhost"` | `"localhost"` |
| `Hos : localhost` ❌ | `Hos: localhost` ✅ |

### Why no loop is needed here

Unlike the Markdown Formatter (which loops over *many* words), each config line only has **one** key and **one** value — accessed directly via `parts[0]` and `parts[1]`. No loop is required to process a single key.

## Implementation

```go
func parseLine(line string) string {
    parts := strings.Split(line, "=")
    key := strings.TrimSpace(parts[0])
    value := strings.TrimSpace(parts[1])

    capitalizedKey := strings.ToUpper(key[:1]) + key[1:]

    return capitalizedKey + ": " + value
}
```

## Running the Program

```bash
go run main.go
```

## Example Runs

| Input | Output |
|---|---|
| `port=8080` | `Port: 8080` |
| `hos = localhost` | `Hos: localhost` |
| `debug = true` | `Debug: true` |

## Concepts Practiced

- `strings.Split` — splitting a string by a custom separator (`"="`)
- `strings.TrimSpace` — removing leading/trailing whitespace
- String slicing (`key[:1]`, `key[1:]`) for capitalizing the first letter
- String concatenation to build formatted output
- Recognizing when a loop is and isn't necessary