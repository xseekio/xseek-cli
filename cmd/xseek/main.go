package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/xseekio/xseek-cli/internal/api"
	"github.com/xseekio/xseek-cli/internal/channel"
	"github.com/xseekio/xseek-cli/internal/commands"
)

var version = "dev"

func usage() {
	fmt.Printf(`xseek — AI visibility from your terminal (v%s)

Usage:
  xseek <command> [arguments]

Commands:
  init                              Install xSeek skills for Claude Code
  claude                            Start Claude Code with xSeek Channel UI
  login <api-key>                   Save API key to ~/.xseek/config
  logout                            Remove saved API key
  skills                            List installed Claude Code skills
  scan robots <domain>              Check AI bot access in robots.txt
  generate llms-txt <domain>        Generate an LLMs.txt for a domain
  websites                          List your tracked websites
  prompts <website>                 List prompts for a website
  prompts visibility <website>      Per question: named or not, who instead, losing, priority subjects
  topics <website>                  Audiences and topics (subjects), ★ = priority
  topics priority <website> <topicId> on|off  Put a subject first in the next action plan
  prompt-runs <website> <promptId>  Latest runs for a prompt
  leaderboard <website>             Brand mention leaderboard
  sources <website>                 AI citation sources
  external-profiles <website>       Directories you already have a profile on
  opportunities <website>           Content gap opportunities
  search-metrics <website>          GSC page-level metrics
  search-queries <website>          GSC search queries
  sitemap-pages <website>           Sitemap pages with AI + GSC data
  ai-visits <website>               AI bot visit logs
  web-searches <website>            LLM web searches behind prompts
  keywords <website> "<topic>"      Keyword research via DataForSEO
  brand-context <website>           Brand voice, tone, and knowledge base
  site-pages <website> [--<filter> <value>]...  Crawled pages as an AI bot reads them (any API filter)
  products <website>                Your product catalog (recommend in B2C content)
  content search <website> --q ".."  Does this site ALREADY cover a subject?
  content conflicts <website>        Articles given the same primary keyword
  articles list <website>           List articles in Content Studio
  articles push <website>           Push a new article (stdin or --file)
  articles get <website> <id>       Get article content
  articles update <website> <id>   Update an existing article's content
  articles publish <website> <id> <url>  Mark article as published
  version                           Print version

Flags:
  --format json                     Output as JSON (works with all commands)
  --pageSize N                      Number of results (default varies)
  --sortBy <field>                  Sort field (command-specific)
  --days N                          Time range in days (7, 30, 90)
  --url <url>                       Filter by URL
  --search <term>                   Search/filter term
  --bot <name>                      Filter by bot name
  --filter <type>                   Filter type (e.g. "attention")

Authentication:
  xseek login YOUR_API_KEY          Save key to ~/.xseek/config (recommended)
  export XSEEK_API_KEY=your_key     Or set via environment variable

Website argument can be a website ID or domain (e.g. yoursite.com).
If you only have one website, it's used automatically.

Get your API key at: https://www.xseek.io/dashboard/api-keys
`, version)
}

var commandHelp = map[string]string{
	"init":              "Usage: xseek init\n\nInstall xSeek skills (slash commands) for Claude Code.\nDownloads the latest skills from GitHub and installs them to ~/.claude/skills/.\n\nAfter running, open Claude Code and type /generate-article to get started.",
	"claude":            "Usage: xseek claude\n\nStart Claude Code with the xSeek Channel UI.\nOpens a web interface at http://127.0.0.1:8787 connected to your Claude Code session.\n\nFlags:\n  --port N    Custom port (default: 8787)\n\nRequires:\n  - Claude Code CLI installed\n  - Node.js installed",
	"skills":            "Usage: xseek skills\n\nList installed xSeek skills for Claude Code.\n\nFlags:\n  --format json    Output as JSON",
	"login":             "Usage: xseek login <api-key>\n\nSave your API key to ~/.xseek/config for future use.",
	"logout":            "Usage: xseek logout\n\nRemove your saved API key.",
	"scan":              "Usage: xseek scan robots <domain>\n\nCheck which AI bots are allowed or blocked in a domain's robots.txt.",
	"generate":          "Usage: xseek generate llms-txt <domain>\n\nGenerate an LLMs.txt file for a domain.",
	"websites":          "Usage: xseek websites\n\nList all tracked websites in your account.\n\nFlags:\n  --format json    Output as JSON",
	"prompts":           "Usage: xseek prompts <website>\n       xseek prompts visibility <website> [--days N] [--threshold N]\n\nList all prompts tracked for a website.\n\nvisibility: per tracked question, how often the AI engines named you and who they\nnamed instead, worst first. Also losing (below the threshold, default 50%),\nlosingByTopic, priorityTopics (the subjects starred as priority, every question\nwon or lost) and idle. Prints the API answer as JSON; --format text for a summary.\n\nFlags:\n  --days N         Window in days (default 30, max 180)\n  --threshold N    Losing below this mention rate (default 50)\n  --format json    Output as JSON",
	"topics":            "Usage: xseek topics <website>\n       xseek topics priority <website> <topicId> on|off\n\nList the website's audiences and their topics (subjects). ★ marks a priority subject.\n\npriority: star or unstar a subject. A priority subject gets at least one action in the\nnext action plan and its actions come first, even when its score is already higher\nthan the others'. Applies from the next plan run. Needs an API key with brand:write.\n\nFlags:\n  --format json    Output as JSON",
	"prompt-runs":       "Usage: xseek prompt-runs <website> <promptId>\n\nShow the latest runs for a specific prompt.\n\nFlags:\n  --pageSize N     Number of results (default 10)\n  --format json    Output as JSON",
	"leaderboard":       "Usage: xseek leaderboard <website>\n\nShow the brand mention leaderboard across all prompts.\n\nFlags:\n  --days N         Time window in days (default 30)\n  --format json    Output as JSON",
	"sources":           "Usage: xseek sources <website>\n\nList AI citation sources — the URLs that AI models cite when mentioning your brand.\n\nFlags:\n  --days N         Filter sources from the last N days (e.g. 1, 7, 30)\n  --pageSize N     Number of results (default 20)\n  --search <term>  Filter by URL, domain, or title\n  --format json    Output as JSON",
	"external-profiles": "Usage: xseek external-profiles <website>\n\nList the directory/platform profiles the brand already maintains (G2, Capterra, …).\nUsed to avoid recommending a listing for a directory you're already on.\n\nFlags:\n  --format json    Output as JSON",
	"opportunities":     "Usage: xseek opportunities <website>\n\nList content gap opportunities found by AI analysis.\n\nFlags:\n  --value <level>  Filter by business value: critical, high, medium, low\n  --type <type>    Filter by content type: blog, comparison, howto, faq\n  --status <s>     Filter by status: open, in_progress, completed, dismissed\n  --pageSize N     Max number of results (default 50)\n  --format json    Output as JSON",
	"cannibalization":   "Usage: xseek cannibalization <website>\n\nFind tracked questions where 2+ of your own URLs are cited (authority split),\nwith a canonical/keep/fold verdict per URL to drive a CONSOLIDATE action.\n\nFlags:\n  --min-urls N     Minimum distinct URLs to flag a cluster (default 2)\n  --days N         Lookback window in days (default 45)\n  --format json    Output as JSON",
	"search-metrics":    "Usage: xseek search-metrics <website>\n\nShow GSC page-level metrics (impressions, clicks, position).\n\nFlags:\n  --pageSize N     Number of results (default 20)\n  --sortBy <field> Sort by: impressions, clicks, position, ctr\n  --search <term>  Filter by URL\n  --format json    Output as JSON",
	"search-queries":    "Usage: xseek search-queries <website>\n\nShow GSC search queries driving traffic.\n\nFlags:\n  --pageSize N     Number of results (default 20)\n  --sortBy <field> Sort by: impressions, clicks, position, ctr\n  --url <url>      Filter by page URL\n  --format json    Output as JSON",
	"sitemap-pages":     "Usage: xseek sitemap-pages <website>\n\nShow sitemap pages with AI visit and GSC data.\n\nFlags:\n  --days N         Time range in days (default 30)\n  --filter <type>  Filter type: \"attention\" for pages with dropping AI traffic\n  --format json    Output as JSON",
	"ai-visits":         "Usage: xseek ai-visits <website>\n\nShow AI bot visit logs.\n\nFlags:\n  --pageSize N     Number of results (default 20)\n  --search <term>  Filter by URL\n  --bot <name>     Filter by bot name\n  --format json    Output as JSON",
	"web-searches":      "Usage: xseek web-searches <website>\n\nShow LLM web searches triggered by your prompts.\n\nFlags:\n  --pageSize N     Number of results (default 20)\n  --format json    Output as JSON",
	"keywords":          "Usage: xseek keywords <website> \"<topic>\"\n\nResearch keywords for a topic using DataForSEO.\nReturns search volume, keyword difficulty, and related keywords.\nAccepts comma-separated topics (max 10).\n\nExamples:\n  xseek keywords mysite.com \"best crm for small business\"\n  xseek keywords mysite.com \"meilleur crm\" --language fr --location 2124\n  xseek keywords mysite.com \"crm tools\" --format json\n\nFlags:\n  --language <code>  Language code (default: en). Examples: fr, es, de, pt\n  --location <code>  Google location code (default: 2840 = US). Common codes:\n                       2124 = Canada, 2250 = France, 2826 = UK,\n                       2276 = Germany, 2724 = Spain, 2076 = Brazil,\n                       2036 = Australia, 2392 = Japan\n  --format json      Output as JSON",
	"brand-context":     "Usage: xseek brand-context <website>\n\nGet the brand brief: tone, identity (adjectives, signature/banned words, anchors,\nsurface rules), voice guidelines, audiences, knowledge entries, and style samples.\nUsed by article generation and rewrite skills to match your brand's voice.\n\nFlags:\n  --format markdown   Render as a single brand brief (best for AI agents)\n  --format json       Output the raw structured response",
	"content":           "Usage: xseek content search <website> [--q \"the question\"] [--kind article|page|knowledge] [--limit <n>] [--min-similarity <0-1>]\n       xseek content conflicts <website>\n\nAsk whether this site already covers a subject, across everything xSeek holds\nfor it, instead of paging a list of titles. `articles list` pages at 20, so on\na site with 399 articles the first page is 5% of the corpus.\n\nWith no --q it returns only the SHAPE of the corpus: how many documents, of\nwhich kind, in which languages.\n\nTwo numbers come back per hit and they are not interchangeable:\n  similarity  cosine, -1..1. THIS is the one to judge on. Above ~0.5 the\n              document is genuinely about the same thing.\n  score       rank fusion. Ordinal only. It orders the list, it does not\n              measure closeness. Never threshold on it.\n\nA match is a starting point, not a verdict. What makes a duplicate is the\nOBJECTIVE, not the vocabulary: same reader, same decision, same competitors\njudged on the same criteria. Read the candidate in full before calling it one.\n\nFlags:\n  --q <query>            The question or subject to check\n  --kind <k>             article | page | knowledge (default: all)\n  --limit <n>            Max results (default 10, max 50)\n  --min-similarity <f>   Cosine floor (default 0.45)\n  --format markdown      Render with excerpts (best for AI agents)\n  --format json          Raw structured response",
	"site-pages":        "Usage: xseek site-pages <website> [--<filter> <value>]...\n\nThe site's crawled pages as a crawler without JavaScript reads them (GPTBot,\nClaudeBot and PerplexityBot do not run it). Every flag is passed to the API as a\nfilter, so new API filters work without a CLI update.\n\n  no filter                  The site summary: issues, schema types, page kinds,\n                             pages that sell, Google index status, overlaps\n  --url <page>               One page in full (add --markdown true for its content)\n  --sells true               The pages that sell: what an article links to\n  --page-kind <k>            homepage, service, product, pricing, location, about...\n  --q \"<words>\"              Words in the URL, title or H1\n  --issue <code>             e.g. noindex, no_structured_data, hreflang_no_return\n  --schema-type <T>          Pages declaring this JSON-LD type (FAQPage, Product...)\n  --missing-schema-type <T>  2xx pages NOT declaring it\n  --tag <t> [--tag-value false]  hasFaq, hasPricing, answersUpFront...\n  --path-prefix </path/>     Only pages under this path\n  --google-indexed <bool>    Search Console verdict (uninspected pages match neither)\n  --max-own-words <n>        Pages with at most n words of their own\n  --has-overlap true         Pages another page repeats at least half of\n  --page <n> --page-size <n> Paging (page size max 200)\n\nFlags combine. Kebab-case or camelCase both work (--page-kind or --pageKind).\nOutput is the API's JSON as sent (null = unmeasured); --format text for a list.",
	"products":          "Usage: xseek products <website> [--<field> <value>]... [--q <query>] [--limit <n>]\n\nList your own product catalog (uploaded via CSV in Brand voice → Products).\nFilter on ANY field the client uploaded — region, category, or a custom column\nlike capacity/make/year. See the filterable fields in `xseek brand-context`.\nB2C content recommends these directly with their own URLs instead of competitors.\n\nFlags:\n  --<field> <value>   Filter on any field (e.g. --region charlevoix --capacity 2)\n  --q <query>         Search name/description\n  --limit <n>         Max results (default 50, max 200)\n  --format markdown   Render as a link list (best for AI agents)\n  --format json       Output the raw structured response",
	"images":            "Usage: xseek images <subcommand> <website> [arguments]\n\nSubcommands:\n  upload <website>   Upload an image (PNG, JPG, WEBP, GIF) and get a public URL\n\nFlags (upload):\n  --file <path>      Path to the image file (required)\n  --alt \"...\"      Alt text for accessibility + SEO\n  --source \"...\"   Provenance tag (e.g. \"competitor-screenshot\", \"product-page\")\n  --format json      Output as JSON\n\nExamples:\n  xseek images upload mysite.com --file ./screenshot.png --alt \"Stripe homepage\" --source competitor-screenshot\n  xseek images upload mysite.com --file ./hero.jpg --alt \"Our product\" --format json",
	"articles":          "Usage: xseek articles <subcommand> <website> [arguments]\n\nSubcommands:\n  list <website>                    List articles in Content Studio\n  push <website>                    Push a new article\n  get <website> <articleId>         Get article content\n  publish <website> <id> <url>      Mark article as published\n\nFlags (list):\n  --status <status>  Filter by status: draft, ready, published\n  --pageSize N       Number of results (default 20)\n  --format json      Output as JSON\n\nFlags (push):\n  --title \"...\"            Article title (required)\n  --file <path>            Read content from file (alternative to stdin)\n  --status <status>        Article status (default: ready)\n  --meta-description \"...\" Meta description (155 chars, the search snippet)\n  --description \"...\"      On-page lede shown under the H1\n  --meta-title \"...\"       <title> tag (60 chars); defaults to --title\n  --keyword-term \"...\"     Primary target keyword (for opportunities linkage)\n  --keywords \"a, b, c\"     ALL target keywords, comma-separated (primary first, max 10)\n  --opportunity-id <uuid>  Link this article to a specific opportunity ID\n  --visuals <path.json>    Screenshot coverage: one entry per named brand,\n                           including brands with no capture and why\n  --claims <path.json>     Fact record: every price and sourced statistic,\n                           with the URL backing it or why there is none\n  --format json            Output as JSON\n\nExamples:\n  xseek articles list mysite.com\n  cat article.md | xseek articles push mysite.com --title \"My Article\"\n  xseek articles push mysite.com --title \"My Article\" --file article.md\n  xseek articles get mysite.com <id>\n  xseek articles publish mysite.com <id> https://blog.com/article",
}

func printCommandHelp(cmd string) {
	if help, ok := commandHelp[cmd]; ok {
		fmt.Println(help)
	} else {
		fmt.Fprintf(os.Stderr, "Unknown command: %s\nRun 'xseek help' for usage.\n", cmd)
	}
}

func main() {
	api.Version = version
	args := os.Args[1:]

	if len(args) == 0 {
		usage()
		os.Exit(0)
	}

	// Extract flags from anywhere in args
	filtered := make([]string, 0, len(args))
	flags := map[string]string{}
	for i := 0; i < len(args); i++ {
		if args[i] == "--help" || args[i] == "-h" {
			flags["help"] = "true"
		} else if args[i] == "--no-browser" {
			flags["no-browser"] = "true"
		} else if args[i] == "--format" && i+1 < len(args) {
			commands.OutputFormat = args[i+1]
			i++
		} else if args[i] == "--format=json" {
			commands.OutputFormat = "json"
		} else if strings.HasPrefix(args[i], "--format=") {
			commands.OutputFormat = strings.TrimPrefix(args[i], "--format=")
		} else if strings.HasPrefix(args[i], "--") && strings.Contains(args[i], "=") {
			kv := strings.SplitN(args[i][2:], "=", 2)
			flags[kv[0]] = kv[1]
		} else if len(args[i]) > 2 && args[i][:2] == "--" && i+1 < len(args) {
			flags[args[i][2:]] = args[i+1]
			i++
		} else {
			filtered = append(filtered, args[i])
		}
	}
	args = filtered

	if len(args) == 0 {
		usage()
		os.Exit(0)
	}

	// Per-command --help
	if _, hasHelp := flags["help"]; hasHelp {
		if len(args) > 0 {
			printCommandHelp(args[0])
		} else {
			usage()
		}
		os.Exit(0)
	}

	switch args[0] {
	case "channel-server":
		// Hidden command — runs the MCP channel server (called by Claude Code via .mcp.json)
		p := 8787
		if flags["port"] != "" {
			if v, err := fmt.Sscanf(flags["port"], "%d", &p); err != nil || v == 0 {
				p = 8787
			}
		}
		if envPort := os.Getenv("CHANNEL_UI_PORT"); envPort != "" {
			fmt.Sscanf(envPort, "%d", &p)
		}
		srv := channel.NewServer(p)
		if err := srv.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "Channel server error: %s\n", err)
			os.Exit(1)
		}

	case "init":
		commands.Init()

	case "claude":
		commands.CloudStart(flags["port"], flags["no-browser"] == "true")

	case "skills":
		commands.ListSkills()

	case "login":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "Usage: xseek login <api-key>")
			os.Exit(1)
		}
		if err := api.SaveConfig("api_key", args[1]); err != nil {
			fmt.Fprintf(os.Stderr, "Error saving API key: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("API key saved to %s\n", api.ConfigPath())
		fmt.Println("You're authenticated. Try: xseek websites")

	case "logout":
		if err := api.SaveConfig("api_key", ""); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("API key removed. You're logged out.")

	case "scan":
		if len(args) < 3 || args[1] != "robots" {
			fmt.Fprintln(os.Stderr, "Usage: xseek scan robots <domain>")
			os.Exit(1)
		}
		commands.ScanRobots(args[2])

	case "generate":
		if len(args) < 3 || args[1] != "llms-txt" {
			fmt.Fprintln(os.Stderr, "Usage: xseek generate llms-txt <domain>")
			os.Exit(1)
		}
		commands.GenerateLLMsTxt(args[2])

	case "websites":
		commands.ListWebsites()

	case "prompts":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "Usage: xseek prompts <website>")
			os.Exit(1)
		}
		if args[1] == "visibility" {
			if len(args) < 3 {
				fmt.Fprintln(os.Stderr, "Usage: xseek prompts visibility <website> [--days N] [--threshold N]")
				os.Exit(1)
			}
			commands.PromptsVisibility(args[2], flags)
			break
		}
		commands.ListPrompts(args[1])

	case "topics":
		if len(args) >= 2 && args[1] == "priority" {
			if len(args) < 5 {
				fmt.Fprintln(os.Stderr, "Usage: xseek topics priority <website> <topicId> on|off")
				os.Exit(1)
			}
			commands.SetTopicPriority(args[2], args[3], args[4])
			break
		}
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "Usage: xseek topics <website>")
			os.Exit(1)
		}
		commands.ListTopics(args[1])

	case "prompt-runs":
		if len(args) < 3 {
			fmt.Fprintln(os.Stderr, "Usage: xseek prompt-runs <website> <promptId>")
			os.Exit(1)
		}
		commands.ListPromptRuns(args[1], args[2], flags["pageSize"])

	case "leaderboard":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "Usage: xseek leaderboard <website>")
			os.Exit(1)
		}
		commands.ReportLeaderboard(args[1], flags["days"])

	case "sources":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "Usage: xseek sources <website>")
			os.Exit(1)
		}
		commands.ListSources(args[1], flags["days"], flags["pageSize"], flags["search"])

	case "external-profiles":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "Usage: xseek external-profiles <website>")
			os.Exit(1)
		}
		commands.ListExternalProfiles(args[1])

	case "opportunities":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "Usage: xseek opportunities <website>")
			os.Exit(1)
		}
		commands.ListOpportunities(args[1], flags["value"], flags["type"], flags["pageSize"], flags["status"])

	case "cannibalization":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "Usage: xseek cannibalization <website>")
			os.Exit(1)
		}
		commands.ListCannibalization(args[1], flags["min-urls"], flags["days"])

	case "search-metrics":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "Usage: xseek search-metrics <website>")
			os.Exit(1)
		}
		commands.ListSearchMetrics(args[1], flags["pageSize"], flags["sortBy"], flags["search"])

	case "search-queries":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "Usage: xseek search-queries <website>")
			os.Exit(1)
		}
		commands.ListSearchQueries(args[1], flags["pageSize"], flags["sortBy"], flags["url"])

	case "sitemap-pages":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "Usage: xseek sitemap-pages <website>")
			os.Exit(1)
		}
		commands.ListSitemapPages(args[1], flags["days"], flags["filter"])

	case "ai-visits":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "Usage: xseek ai-visits <website>")
			os.Exit(1)
		}
		commands.ListAIVisits(args[1], flags["pageSize"], flags["search"], flags["bot"])

	case "web-searches":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "Usage: xseek web-searches <website>")
			os.Exit(1)
		}
		commands.ListWebSearches(args[1], flags["pageSize"])

	case "keywords":
		if len(args) < 3 {
			fmt.Fprintln(os.Stderr, "Usage: xseek keywords <website> \"<topic>\"")
			os.Exit(1)
		}
		commands.SearchKeywords(args[1], args[2], flags["language"], flags["location"])

	case "brand-context":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "Usage: xseek brand-context <website>")
			os.Exit(1)
		}
		commands.GetBrandContext(args[1])

	case "content":
		if len(args) < 2 {
			printCommandHelp("content")
			os.Exit(1)
		}
		switch args[1] {
		case "search":
			if len(args) < 3 {
				fmt.Fprintln(os.Stderr, "Usage: xseek content search <website> [--q \"the question\"] [--kind article|page] [--limit <n>]")
				os.Exit(1)
			}
			commands.SearchContent(args[2], flags)
		case "conflicts", "keyword-conflicts":
			if len(args) < 3 {
				fmt.Fprintln(os.Stderr, "Usage: xseek content conflicts <website>")
				os.Exit(1)
			}
			commands.KeywordConflicts(args[2])
		default:
			fmt.Fprintf(os.Stderr, "Unknown content subcommand: %s\nRun 'xseek content --help' for usage.\n", args[1])
			os.Exit(1)
		}

	case "site-pages":
		if len(args) < 2 {
			printCommandHelp("site-pages")
			os.Exit(1)
		}
		commands.SitePages(args[1], flags)

	case "products":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "Usage: xseek products <website> [--<field> <value>]... [--q <query>] [--limit <n>]")
			os.Exit(1)
		}
		commands.ListProducts(args[1], flags)

	case "images":
		if len(args) < 2 {
			printCommandHelp("images")
			os.Exit(1)
		}
		switch args[1] {
		case "upload":
			if len(args) < 3 {
				fmt.Fprintln(os.Stderr, "Usage: xseek images upload <website> --file <path> [--alt \"...\"] [--source \"...\"]")
				os.Exit(1)
			}
			commands.UploadImage(args[2], flags["file"], flags["alt"], flags["source"])
		default:
			fmt.Fprintf(os.Stderr, "Unknown images subcommand: %s\nRun 'xseek images --help' for usage.\n", args[1])
			os.Exit(1)
		}

	case "articles":
		if len(args) < 2 {
			printCommandHelp("articles")
			os.Exit(1)
		}
		switch args[1] {
		case "list":
			if len(args) < 3 {
				fmt.Fprintln(os.Stderr, "Usage: xseek articles list <website>")
				os.Exit(1)
			}
			commands.ListArticles(args[2], flags["status"], flags["pageSize"])
		case "push":
			if len(args) < 3 {
				fmt.Fprintln(os.Stderr, "Usage: xseek articles push <website> --title \"...\"")
				os.Exit(1)
			}
			commands.PushArticle(args[2], flags["title"], flags["file"], flags["status"], flags["meta-description"], flags["keyword-term"], flags["keywords"], flags["opportunity-id"], flags["visuals"], flags["description"], flags["meta-title"], flags["claims"])
		case "get":
			if len(args) < 4 {
				fmt.Fprintln(os.Stderr, "Usage: xseek articles get <website> <articleId>")
				os.Exit(1)
			}
			commands.GetArticle(args[2], args[3])
		case "update":
			if len(args) < 4 {
				fmt.Fprintln(os.Stderr, "Usage: xseek articles update <website> <articleId> [--file article.md] [--title \"...\"] [--status draft] [--opportunity-id <uuid>|none] [--visuals <path.json>]")
				os.Exit(1)
			}
			commands.UpdateArticle(args[2], args[3], flags["file"], flags["title"], flags["status"], flags["meta-description"], flags["opportunity-id"], flags["visuals"], flags["description"], flags["meta-title"], flags["claims"])
		case "publish":
			if len(args) < 5 {
				fmt.Fprintln(os.Stderr, "Usage: xseek articles publish <website> <articleId> <url>")
				os.Exit(1)
			}
			commands.PublishArticle(args[2], args[3], args[4])
		case "comments":
			if len(args) < 4 {
				fmt.Fprintln(os.Stderr, "Usage: xseek articles comments <website> <articleId> [--resolve <commentId>]")
				os.Exit(1)
			}
			if resolveId := flags["resolve"]; resolveId != "" {
				commands.ResolveComment(args[2], args[3], resolveId)
			} else {
				commands.ListComments(args[2], args[3])
			}
		default:
			fmt.Fprintf(os.Stderr, "Unknown articles subcommand: %s\nRun 'xseek articles --help' for usage.\n", args[1])
			os.Exit(1)
		}

	case "version":
		fmt.Printf("xseek v%s\n", version)

	case "help", "--help", "-h":
		usage()

	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\nRun 'xseek help' for usage.\n", args[0])
		os.Exit(1)
	}
}
