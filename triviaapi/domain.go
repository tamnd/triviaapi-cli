package triviaapi

import (
	"context"
	"strings"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

// domain.go exposes The Trivia API as a kit Domain: a driver that a
// multi-domain host (ant) enables with a single blank import,
//
//	import _ "github.com/tamnd/triviaapi-cli/triviaapi"
//
// exactly as a database/sql program enables a driver with `import _
// "github.com/lib/pq"`. The init below registers it; the host then
// dereferences triviaapi:// URIs by routing to the operations Register
// installs. The same Domain also builds the standalone triviaapi binary
// (see cli.NewApp), so the binary and a host share one source of truth.
func init() { kit.Register(Domain{}) }

// Domain is the triviaapi driver. It carries no state; the per-run client is
// built by the factory Register hands kit.
type Domain struct{}

// Info describes the scheme, the hostnames a pasted link is matched against,
// and the identity reused for the binary's help and version.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "triviaapi",
		Hosts:  []string{Host},
		Identity: kit.Identity{
			Binary: "triviaapi",
			Short:  "Fetch trivia questions and categories from The Trivia API",
			Long: `triviaapi reads public trivia data from the-trivia-api.com over HTTPS,
shapes it into clean records, and prints output that pipes into the rest
of your tools. No API key needed.`,
			Site: Host,
			Repo: "https://github.com/tamnd/triviaapi-cli",
		},
	}
}

// Register installs the client factory and every operation onto app.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	kit.Handle(app, kit.OpMeta{
		Name: "questions", Group: "read", List: true,
		Summary: "Fetch trivia questions",
	}, getQuestions)

	kit.Handle(app, kit.OpMeta{
		Name: "categories", Group: "read", List: true,
		Summary: "List all trivia categories",
	}, getCategories)
}

// newClient builds the client from the host-resolved config.
func newClient(_ context.Context, cfg kit.Config) (any, error) {
	c := NewClient()
	if cfg.UserAgent != "" {
		c.UserAgent = cfg.UserAgent
	}
	if cfg.Rate > 0 {
		c.Rate = cfg.Rate
	}
	if cfg.Retries > 0 {
		c.Retries = cfg.Retries
	}
	if cfg.Timeout > 0 {
		c.HTTP.Timeout = cfg.Timeout
	}
	return c, nil
}

// --- inputs ---

type questionsIn struct {
	Limit      int    `kit:"flag,inherit" help:"number of questions to fetch (1-50)"`
	Categories string `kit:"flag" help:"comma-separated category slugs"`
	Difficulty string `kit:"flag" help:"difficulty: easy, medium, or hard"`
	Client     *Client `kit:"inject"`
}

type categoriesIn struct {
	Client *Client `kit:"inject"`
}

// --- handlers ---

func getQuestions(ctx context.Context, in questionsIn, emit func(*Question) error) error {
	cats := joinCategories(in.Categories)
	diff := strings.TrimSpace(in.Difficulty)
	qs, err := in.Client.GetQuestions(ctx, in.Limit, cats, diff)
	if err != nil {
		return mapErr(err)
	}
	for _, q := range qs {
		if err := emit(q); err != nil {
			return err
		}
	}
	return nil
}

func getCategories(ctx context.Context, in categoriesIn, emit func(*CategoryInfo) error) error {
	cats, err := in.Client.GetCategories(ctx)
	if err != nil {
		return mapErr(err)
	}
	for _, c := range cats {
		if err := emit(c); err != nil {
			return err
		}
	}
	return nil
}

// --- Resolver: the URI-native string functions, pure and network-free ---

// Classify is not meaningful for a pure-API service with no page-like URIs.
// Return an error so `ant resolve` gracefully reports unsupported input.
func (Domain) Classify(input string) (uriType, id string, err error) {
	return "", "", errs.Usage("triviaapi URIs are not addressable by reference: %q", input)
}

// Locate is the inverse of Classify; not applicable for this domain.
func (Domain) Locate(uriType, id string) (string, error) {
	return "", errs.Usage("triviaapi has no resource type %q", uriType)
}

// --- helpers ---

func mapErr(err error) error {
	return err
}
