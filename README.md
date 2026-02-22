# notion-filter

A Go library for filtering Notion Cabinet pages through a pipeline:

**Notion Search → Cabinet Candidate Selection → AI Tag Resolution → Ready Extraction**

## Packages

- `notion/` - Notion API client wrapper (search, query database, get pages)
- `cabinet/` - Cabinet candidate selector (filter and score Cabinet pages)
- `tag/` - AI tag resolver (resolve tag relations + suggest tags by keyword)
- `filter/` - Ready extractor (extract pages with "Ready" status)

## Usage

```go
import (
    "context"
    "fmt"
    "github.com/notion-filter/filter"
)

func main() {
    ctx := context.Background()

    extractor := filter.NewExtractorFromConfig(filter.Config{
        NotionToken:       "your-notion-token",
        CabinetDatabaseID: "3f36c137-cecd-410a-95f9-e7f867da1b4d",
        TagDatabaseID:     "b3e7bf59-fed3-4700-b7be-33f2bc439825",
    })

    // Full pipeline: Search → Cabinet → AI Tags → Ready
    readyPages, err := extractor.ExtractReady(ctx)
    if err != nil {
        panic(err)
    }

    fmt.Println(filter.Summary(readyPages))
}
```

## Pipeline Steps

1. **Notion Search** (`notion` package): Query Cabinet database pages via Notion API
2. **Cabinet Candidate Selection** (`cabinet` package): Filter pages by status, score by priority
3. **AI Tag Resolution** (`tag` package): Resolve Tag relation IDs → names, suggest tags via keyword matching
4. **Ready Extraction** (`filter` package): Extract only pages with `Status == "Ready"`

## Database IDs

- Cabinet DB: `3f36c137-cecd-410a-95f9-e7f867da1b4d`
- Tag DB: `b3e7bf59-fed3-4700-b7be-33f2bc439825`
