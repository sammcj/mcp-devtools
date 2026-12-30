# Internet Search Tool

The Internet Search tool provides a unified interface for searching across multiple search providers, supporting web, image, news, video, and local search capabilities. It supports multiple queries executed in parallel.

## Overview

Instead of managing separate tools for different search providers, the Internet Search tool gives you access to multiple search engines through a single interface. It automatically handles provider-specific requirements and normalises results.

**Parallel Query Execution**: Pass multiple queries in a single call to execute them concurrently. The tool manages a worker pool to process queries efficiently while respecting rate limits.

**Automatic Fallback**: The tool includes automatic fallback functionality. If a provider fails (e.g., rate limited, network error), it automatically retries with other available providers that support the requested search type. This ensures reliable search results even when primary providers are temporarily unavailable.

## Supported Providers

### Brave Search
Requires free API key

- **Internet Search**: General internet search with fresh results
- **Image Search**: Search for images with metadata
- **News Search**: Recent news articles and events
- **Video Search**: Video content with metadata
- **Local Search**: Local businesses and points of interest (Pro API required)

### DuckDuckGo
- **Internet Search**: Free privacy-focused internet search (no API key required)

### Google Custom Search
- **Internet Search**: General internet search with Google's quality
- **Image Search**: Search for images with comprehensive metadata
- **Note**: Requires Google API key and Custom Search Engine ID

### SearXNG
- **Internet Search**: Privacy-focused self-hosted search aggregation
- **Image Search**: Images via SearXNG instance
- **News Search**: News articles via SearXNG
- **Video Search**: Video content via SearXNG

### Kagi Search
- **Internet Search**: Fast, privacy-focused search with high-quality results
- **Note**: Requires Kagi API key (requires Kagi subscription and search API enabled, see https://help.kagi.com/kagi/api/search.html)

### Keenable Search
- **Web Search**: General web search with optional site and publication-date filters
- **Note**: Requires `KEENABLE_API_KEY`. Set `provider` to `keenable` in the tool call to use it.

## Configuration

Example MCP Client Configuration:

```json
{
  "mcpServers": {
    "dev-tools": {
      "type": "stdio",
      "command": "/path/to/mcp-devtools",
      "env": {
        "BRAVE_API_KEY": "your-brave-api-key",
        "GOOGLE_SEARCH_API_KEY": "your-google-api-key",
        "GOOGLE_SEARCH_ID": "your-search-engine-id",
        "KAGI_API_KEY": "your-kagi-api-key",
        "SEARXNG_BASE_URL": "https://your-searxng-instance.com"
      }
    }
  }
}
```

### Provider Tool Registration

Providers are **only registered if properly configured**:

- **Brave**: Registered only if `BRAVE_API_KEY` is set
- **DuckDuckGo**: Always registered (no configuration required)
- **Google**: Registered only if both `GOOGLE_SEARCH_API_KEY` and `GOOGLE_SEARCH_ID` are set
- **SearXNG**: Registered only if `SEARXNG_BASE_URL` is set and valid
- **Kagi**: Registered only if `KAGI_API_KEY` is set

The fallback chain automatically adjusts based on which providers are available with progressive delays (1s, 2s, 3s) between attempts to prevent rapid-fire rate limiting:

**Example Scenarios:**

| Configuration                                         | Fallback Order                               | Behaviour                                                  |
|-------------------------------------------------------|----------------------------------------------|------------------------------------------------------------|
| Only `BRAVE_API_KEY` set                              | Brave → DuckDuckGo                           | If Brave fails, waits 1s then tries DuckDuckGo             |
| Only `GOOGLE_SEARCH_API_KEY` + `GOOGLE_SEARCH_ID` set | Google → DuckDuckGo                          | If Google fails, waits 1s then tries DuckDuckGo            |
| Only `KAGI_API_KEY` set                               | Kagi → DuckDuckGo                            | If Kagi fails, waits 1s then tries DuckDuckGo              |
| Only `SEARXNG_BASE_URL` set                           | SearXNG → DuckDuckGo                         | If SearXNG fails, waits 1s then tries DuckDuckGo           |
| All providers configured                              | Brave → Google → Kagi → SearXNG → DuckDuckGo | Maximum resilience: tries all five with progressive delays |
| Nothing configured                                    | DuckDuckGo only                              | Only DuckDuckGo available, no fallback needed              |

**Important**: Unconfigured providers are **not** included in the fallback chain. The tool won't waste time attempting to use providers that aren't properly set up.

### Brave Search Setup
Get your API key from [Brave Search API](https://brave.com/search/api/) and set:

```bash
BRAVE_API_KEY="your-brave-api-key"
```

### Kagi Search Setup
Get your API key from [Kagi Search API](https://kagi.com/settings?p=api) (requires Kagi subscription) and set:

```bash
KAGI_API_KEY="your-kagi-api-key"
```

**Note**: Kagi API access requires an active Kagi subscription. API tokens can be generated from your Kagi account settings.

### Keenable Search Setup
Set `KEENABLE_API_KEY` to enable Keenable as an optional alternative to Google Custom Search.

```json
{
  "query": ["golang best practices"],
  "provider": "keenable",
  "count": 5,
  "keenable_site": "go.dev",
  "keenable_published_after": "1mo"
}
```

Keenable supports only `web` searches and returns 1 to 50 results. `keenable_site` and `keenable_published_after` are optional. Keenable is never used as the default or as an automatic fallback, and an error from Keenable is returned directly. See the [Keenable Search API reference](https://docs.keenable.ai/api-reference/search).

### SearXNG Setup
For self-hosted or public SearXNG instances:

```bash
SEARXNG_BASE_URL="https://your-searxng-instance.com"
# Optional authentication:
SEARXNG_USERNAME="your-username"
SEARXNG_PASSWORD="your-password"
```

### DuckDuckGo
No configuration required - works out of the box.

### Google Custom Search Setup

Google search requires **two** separate configurations:

#### Step 1: Get API Key from Google Cloud Console

1. Go to [Google Cloud Console - APIs & Services - Credentials](https://console.cloud.google.com/apis/credentials)
2. Create a new API key (or use an existing one)
3. **Important**: Enable the Custom Search API for your project:
   - Go to [Custom Search API Library](https://console.cloud.google.com/apis/library/customsearch.googleapis.com)
   - Click **ENABLE** (if not already enabled)
4. Copy your API key → this is your `GOOGLE_SEARCH_API_KEY`

#### Step 2: Create Search Engine and Get Search Engine ID

1. Go to [Programmable Search Engine Control Panel](https://programmablesearchengine.google.com/controlpanel/overview)
2. Click **Add** to create a new search engine
3. **Important**: Select "Search the entire web" (not specific sites)
4. Create the search engine
5. In your search engine's overview page, find the "Search engine ID" (starts with a letter, looks like `82c8a03a3cb0542d2`)
6. Copy this ID → this is your `GOOGLE_SEARCH_ID`

#### Step 3: Configure Environment

```bash
GOOGLE_SEARCH_API_KEY="AIza...your-api-key-from-cloud-console..." # Your API key
GOOGLE_SEARCH_ID="abcdefg1234"  # Your search engine ID
```

**Important Notes**:
- You need **both** the API key (from Cloud Console) **and** the Search Engine ID (from Programmable Search Engine)
- The Custom Search API must be **enabled** in your Google Cloud project
- Free tier: 100 queries/day
- Paid tier: $5 per 1000 queries (up to 10,000/day)

### Rate Limiting and Parallel Execution Configuration

The Internet Search tool supports configurable rate limiting and parallel execution:

- **`INTERNET_SEARCH_RATE_LIMIT`**: Maximum HTTP requests per second to search providers
  - **Default**: `1`
  - **Description**: Controls the rate of HTTP requests to prevent overwhelming search provider APIs
  - **Example**: `INTERNET_SEARCH_RATE_LIMIT=2` allows up to 2 requests per second

- **`INTERNET_SEARCH_MAX_PARALLEL`**: Maximum concurrent search queries
  - **Default**: `3`
  - **Description**: Controls how many queries execute in parallel when multiple queries are provided
  - **Example**: `INTERNET_SEARCH_MAX_PARALLEL=5` allows up to 5 concurrent searches
  - **Note**: All parallel queries share the rate limiter, so requests are naturally queued to respect API quotas

### Security Features

- **Rate Limiting**: Configurable request rate limiting protects against overwhelming external search provider APIs
- **Input Validation**: Comprehensive validation of search parameters and provider selection
- **Error Handling**: Graceful handling of network issues and API failures
- **Trusted Sources**: Only queries established search provider APIs (Brave, Google, Kagi, SearXNG, DuckDuckGo)

## Usage Examples

While intended to be activated via a prompt to an agent, below are some example JSON tool calls.

### Single Query Internet Search
```json
{
  "name": "internet_search",
  "arguments": {
    "type": "web",
    "query": ["golang best practices"],
    "count": 10,
    "provider": "brave",
    "freshness": "pw"
  }
}
```

### Multiple Queries in Parallel
```json
{
  "name": "internet_search",
  "arguments": {
    "type": "web",
    "query": ["golang best practices", "rust vs go performance", "python async patterns"],
    "count": 5
  }
}
```

### Image Search
```json
{
  "name": "internet_search",
  "arguments": {
    "type": "image",
    "query": ["golang gopher mascot"],
    "count": 3,
    "provider": "searxng"
  }
}
```

### News Search
```json
{
  "name": "internet_search",
  "arguments": {
    "type": "news",
    "query": ["artificial intelligence breakthrough"],
    "count": 10,
    "provider": "brave",
    "freshness": "pd"
  }
}
```

### Video Search
```json
{
  "name": "internet_search",
  "arguments": {
    "type": "video",
    "query": ["golang tutorial"],
    "count": 10,
    "provider": "searxng"
  }
}
```

### Local Search (Brave Pro Required)
```json
{
  "name": "internet_search",
  "arguments": {
    "type": "local",
    "query": ["coffee shops near Fitzroy"],
    "count": 5,
    "provider": "brave"
  }
}
```

### Kagi Internet Search
```json
{
  "name": "internet_search",
  "arguments": {
    "type": "web",
    "query": ["golang best practices"],
    "count": 10,
    "provider": "kagi"
  }
}
```

### DuckDuckGo Internet Search
```json
{
  "name": "internet_search",
  "arguments": {
    "type": "web",
    "query": ["golang best practices"],
    "count": 5,
    "provider": "duckduckgo"
  }
}
```

## Parameters Reference

### Core Parameters
- **`type`** (optional): Search type - `web`, `image`, `news`, `video`, `local` (default: `web`)
- **`query`** (required): Array of search query strings - multiple queries execute in parallel
- **`provider`** (optional): Provider to use - `brave`, `google`, `kagi`, `searxng`, `duckduckgo`, `keenable`
- **`count`** (optional): Number of results per query to return

### Brave-Specific Parameters
- **`freshness`**: Time filter for results
  - `pd`: Past 24 hours
  - `pw`: Past week
  - `pm`: Past month
  - `py`: Past year
  - `YYYY-MM-DDtoYYYY-MM-DD`: Custom date range
- **`offset`**: Pagination offset (internet search only)

### Google-Specific Parameters
- **`start`**: Start index for pagination (default: 0, increments of 10)

### SearXNG-Specific Parameters
- **`time_range`**: Time filter - `day`, `week`, `month`, `year`

## Response Structure

The tool returns results in a structured format with per-query results and summary statistics:

```json
{
  "searches": [
    {
      "query": "golang best practices",
      "provider": "brave",
      "results": [
        {
          "title": "Effective Go",
          "url": "https://go.dev/doc/effective_go",
          "description": "Tips for writing clear, idiomatic Go code..."
        }
      ]
    },
    {
      "query": "rust vs go performance",
      "provider": "duckduckgo",
      "results": [...]
    }
  ],
  "summary": {
    "total": 2,
    "successful": 2,
    "failed": 0
  }
}
```

### Partial Success Handling

When some queries succeed and others fail, the response includes both:

```json
{
  "searches": [
    {
      "query": "successful query",
      "provider": "brave",
      "results": [...]
    },
    {
      "query": "failed query",
      "error": "all providers failed: brave: rate limited; duckduckgo: timeout",
      "results": []
    }
  ],
  "summary": {
    "total": 2,
    "successful": 1,
    "failed": 1
  }
}
```

## Search Types

### Internet Search
Best for general information gathering, research, and finding relevant websites.

**Example Results:**
- Page titles and descriptions
- URLs and snippets
- Publication dates
- Source metadata

### Image Search
Find relevant images with metadata for presentations, documentation, or reference.

**Example Results:**
- Image URLs and thumbnails
- Alt text and descriptions
- Source websites
- Image dimensions

### News Search
Stay updated with recent events and news articles from various sources.

**Example Results:**
- Article headlines and summaries
- Publication dates and sources
- Author information
- News category tags

### Video Search
Discover educational content, tutorials, and relevant video material.

**Example Results:**
- Video titles and descriptions
- Video URLs and thumbnails
- Duration and view counts
- Source platforms

### Local Search
Find local businesses, restaurants, and services (Brave Pro API required).

**Example Results:**
- Business names and descriptions
- Addresses and contact information
- Ratings and reviews
- Opening hours

## Fallback Behaviour

The Internet Search tool automatically handles provider failures with intelligent fallback:

### How Fallback Works

1. **Default Mode** (no provider specified):
   - Tries providers in priority order: Brave → SearXNG → DuckDuckGo
   - Automatically retries with next available provider if current one fails
   - Only tries providers that support the requested search type
   - Adds metadata to results indicating fallback occurred

2. **Explicit Provider Mode** (provider parameter specified):
   - Uses only the specified provider
   - No automatic fallback
   - Returns error if provider fails

### Fallback Priority

The tool uses this priority order when selecting providers:
1. **Brave** - Best performance and features (when API key configured)
2. **Google** - High quality results with comprehensive metadata (when API key + CX configured)
3. **Kagi** - Fast, privacy-focused search with high-quality results (when API key configured)
4. **SearXNG** - Privacy-focused with language options (when instance configured)
5. **DuckDuckGo** - Always available fallback (no configuration needed)

### Metadata in Fallback Results

When fallback occurs, search results include additional metadata:
- `fallback_used: true` - Indicates a fallback provider was used
- `original_provider_errors: [...]` - Lists errors from failed providers
- `provider: "provider_name"` - Shows which provider ultimately succeeded

## Provider Selection Guide

### When to Use Brave Search
- **Best for**: Fresh, comprehensive results with strong English content
- **Pros**: Fast, reliable, good metadata, local search support
- **Cons**: Requires API key, usage limits based on plan

### When to Use Google Custom Search
- **Best for**: High-quality results with comprehensive metadata
- **Pros**: Google's search quality, good for web and image search, well-structured results
- **Cons**: Requires API key + Custom Search Engine ID, 100 queries/day free limit, $5 per 1000 queries paid

### When to Use Kagi Search
- **Best for**: Fast, high-quality results with privacy focus
- **Pros**: No ads, no tracking, high-quality results, fast performance, includes thumbnails when available
- **Cons**: Requires paid Kagi subscription, API access requires subscription

### When to Use SearXNG
- **Best for**: Privacy-focused search, aggregated results
- **Pros**: No tracking, multiple search engines, self-hostable
- **Cons**: Requires instance setup, variable performance

### When to Use DuckDuckGo
- **Best for**: Quick internet searches without setup
- **Pros**: No API key required, privacy-focused, reliable
- **Cons**: Limited to internet search only, fewer customisation options, rate-limited HTML scraping

## Common Use Cases

### Research Workflow
1. Start with internet search to get overview
2. Use news search for recent developments
3. Find images for visual references
4. Look up video tutorials for complex topics

### Content Creation
1. Internet search for background information
2. Image search for visual assets
3. News search for current events
4. Video search for tutorial references

### Development Research
1. Internet search for technical documentation
2. Video search for coding tutorials
3. News search for technology updates
4. Image search for architecture diagrams

## Rate Limits and Quotas

### Brave Search
- **Free Plan**: 2,000 queries/month
- **Pro Plan**: 20,000 queries/month + local search
- **Enterprise**: Custom limits

### Google Custom Search
- **Free Tier**: 100 queries/day
- **Paid Tier**: $5 per 1000 queries (up to 10,000/day)
- **Note**: Requires both API key and Custom Search Engine configuration

### Kagi Search
- Based on your Kagi subscription plan
- API access requires an active Kagi subscription
- No separate API quota limits beyond your subscription

### SearXNG
- Depends on instance configuration
- Self-hosted instances have no built-in limits

### DuckDuckGo
- No official limits for reasonable usage
- Rate limited via 202 status code when automated requests detected

## Error Handling

The tool provides clear error messages for common issues:
- Missing API keys
- Invalid query parameters
- Network connectivity problems
- Provider-specific errors
- Rate limit exceeded

## Performance Tips

1. **Use appropriate result counts** - Request only what you need
2. **Leverage freshness filters** - Reduce processing time for time-sensitive queries
3. **Choose providers wisely** - Match provider strengths to your use case
4. **Cache results** - The tool includes intelligent caching for repeated queries

---

For technical implementation details, see the [Internet Search source documentation](../../internal/tools/internetsearch/README.md).
