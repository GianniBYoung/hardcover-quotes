package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/log"
	"github.com/machinebox/graphql"
)

const apiURL = "https://api.hardcover.app/v1/graphql"

var authToken string

type PrettyQuote struct {
	Quote                string `json:"quote"`
	BookTitle            string `json:"book_title"`
	BookSubTitle         string `json:"book_subtitle"`
	BookAuthor           string `json:"book_author"`
	HardcoverUser        string `json:"user"`
	HardcoverFlair       string `json:"flair"`
	HardcoverProfileLink string `json:"profile_link"`
	Location             string `json:"location"`
}

type Position struct {
	Type     *string  `json:"type"`
	Value    *float64 `json:"value"`
	Percent  *float64 `json:"percent"`
	Possible *float64 `json:"possible"`
}

// formatLocation renders a journal entry's position as a human-readable string,
// e.g. "p. 11 of 464" or "26%". Returns "" when no location is set.
func formatLocation(pos *Position) string {
	if pos == nil {
		return ""
	}
	if pos.Value != nil && pos.Type != nil && *pos.Type == "pages" {
		loc := fmt.Sprintf("p. %d", int(*pos.Value))
		if pos.Possible != nil && *pos.Possible > 0 {
			loc += fmt.Sprintf(" of %d", int(*pos.Possible))
		}
		return loc
	}
	if pos.Percent != nil {
		return fmt.Sprintf("%.0f%%", *pos.Percent)
	}
	return ""
}

type Response struct {
	Me []struct {
		Username     string `json:"username"`
		USERID       int    `json:"id"`
		Flair        string `json:"flair"`
		Book_count   int    `json:"books_count"`
		Quoted_books []struct {
			Reading_journals []struct {
				Quote    string `json:"entry"`
				Metadata struct {
					Position *Position `json:"position"`
				} `json:"metadata"`
			} `json:"reading_journals"`
			Book struct {
				Book_id       int    `json:"id"`
				Book_title    string `json:"title"`
				Book_subtitle string `json:"subtitle"`
				Contributions []struct {
					Author struct {
						Name string `json:"name"`
					} `json:"author"`
				} `json:"contributions"`
			} `json:"book"`
		} `json:"user_books"`
	} `json:"me"`
}

func (q PrettyQuote) sendWebhook(url string) error {
	jsonData, err := json.Marshal(struct {
		MergeVariables PrettyQuote `json:"merge_variables"`
	}{MergeVariables: q})
	if err != nil {
		return fmt.Errorf("marshalling quote to JSON: %w", err)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("posting webhook: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("webhook responded with status: %s", resp.Status)
	}

	return nil
}

func queryUserInfo(
	ctx context.Context,
	client graphql.Client,
) (*Response, error) {

	// Define the GraphQL query
	user_info_request := graphql.NewRequest(`
		query MyQuery {
		me {
	 		username
			id
			flair
			books_count
			user_books(
			where: {reading_journals: {entry: {_is_null: false}, event: {_eq: "quote"}}}
			) {
			reading_journals(where: {event: {_eq: "quote"}}) {
				entry
				event
				metadata
			}
			book {
				id
				subtitle
				title
				contributions {
				author {
					name
				}
				}
			}
			}
		}
		}
    `)
	user_info_request.Header.Set("Authorization", authToken)
	user_info_request.Header.Set(
		"User-Agent",
		"hcq - https://github.com/GianniBYoung/hardcover-quotes",
	)

	var resp Response

	if err := client.Run(ctx, user_info_request, &resp); err != nil {
		return nil, fmt.Errorf("error making GraphQL request: %w", err)
	}

	return &resp, nil
}

func init() {
	log.SetReportTimestamp(false)
	switch strings.ToLower(os.Getenv("HCQ_INFO_LEVEL")) {
	case "debug":
		log.SetLevel(log.DebugLevel)
	case "info":
		log.SetLevel(log.InfoLevel)
	default:
		log.SetLevel(log.WarnLevel)
	}
}

func printQuote(quote PrettyQuote) {
	var b strings.Builder

	b.WriteString(quote.BookTitle)
	if quote.BookSubTitle != "" {
		b.WriteString(" - ")
		b.WriteString(quote.BookSubTitle)
	}

	b.WriteString("\n")
	b.WriteString("\tby ")
	b.WriteString(quote.BookAuthor)
	b.WriteString("\n\n~~~~~~~~~~~~~~~\n")
	b.WriteString(quote.Quote)
	b.WriteString("\n~~~~~~~~~~~~~~~\n")
	if quote.Location != "" {
		b.WriteString("\t(")
		b.WriteString(quote.Location)
		b.WriteString(")\n")
	}
	b.WriteString("\n")
	b.WriteString(quote.HardcoverUser)
	b.WriteString(" - ")
	b.WriteString(quote.HardcoverFlair)
	b.WriteString(" - ")
	b.WriteString(quote.HardcoverProfileLink)
	fmt.Println(b.String())

}

func main() {
	authToken = os.Getenv("HARDCOVER_API_TOKEN")
	if authToken == "" {
		log.Fatal("HARDCOVER_API_TOKEN is not set")
	}

	authToken = strings.TrimSpace(authToken)
	if !strings.HasPrefix(authToken, "Bearer ") {
		authToken = "Bearer " + authToken
	}

	client := graphql.NewClient(apiURL)
	ctx := context.Background()

	user_info_response, err := queryUserInfo(ctx, *client)
	if err != nil {
		log.Fatal("query error", "err", err)
	}

	if len(user_info_response.Me) == 0 {
		log.Error("No user data received from Hardcover")
		os.Exit(1)
	}

	user := user_info_response.Me[0]
	quotedBooks := user.Quoted_books

	if len(quotedBooks) == 0 {
		log.Warn("No books with quotes found in reading journals")
		os.Exit(0)
	}

	random_book_index := rand.Intn(len(quotedBooks))
	random_book := quotedBooks[random_book_index].Book

	log.Info("", "Username", user.Username)
	log.Info("", "Flair", user.Flair)
	log.Debug("", "random_book_id", random_book.Book_id)
	log.Info("", "random_book_title", random_book.Book_title)

	journals := quotedBooks[random_book_index].Reading_journals
	if len(journals) == 0 {
		log.Warn("Selected book has no quote entries")
		os.Exit(0)
	}

	log.Infof("Finding random quote from %s", random_book.Book_title)
	journal := journals[rand.Intn(len(journals))]
	quote := strings.TrimSpace(journal.Quote)

	author := "Unknown Author"
	if len(random_book.Contributions) > 0 && random_book.Contributions[0].Author.Name != "" {
		author = random_book.Contributions[0].Author.Name
	}

	exportedQuote := PrettyQuote{
		Quote:                quote,
		BookTitle:            random_book.Book_title,
		BookSubTitle:         random_book.Book_subtitle,
		BookAuthor:           author,
		HardcoverUser:        user.Username,
		HardcoverFlair:       user.Flair,
		HardcoverProfileLink: fmt.Sprintf("https://hardcover.app/@%s", user.Username),
		Location:             formatLocation(journal.Metadata.Position),
	}

	printQuote(exportedQuote)

	webhookURL := os.Getenv("HCQ_WEBHOOK_URL")
	if webhookURL != "" {
		if err := exportedQuote.sendWebhook(webhookURL); err != nil {
			log.Error("error sending webhook", "err", err)
			os.Exit(1)
		}
		log.Info("webhook sent", "url", webhookURL)
	}
}
