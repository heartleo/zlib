package cli

import (
	"fmt"
	"html"
	"io"
	"strings"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	zlib "github.com/heartleo/zlib/internal/zlib"
	"github.com/mattn/go-runewidth"
	"github.com/spf13/cobra"
)

var recommendedCmd = newBookFeedCommand("recommended", "Show recommended books", "Browse recommended books", func(c *zlib.Client) ([]zlib.Book, error) {
	return c.RecommendedBooks()
})

var mostPopularCmd = newBookFeedCommand("most-popular", "Show most popular books", "Browse the most popular books", func(c *zlib.Client) ([]zlib.Book, error) {
	return c.MostPopularBooks()
})

func newBookFeedCommand(name, description, summary string, load func(*zlib.Client) ([]zlib.Book, error)) *cobra.Command {
	cmd := &cobra.Command{
		Use:   name,
		Short: description,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := loadClient()
			if err != nil {
				return err
			}
			fetch := func() ([]zlib.Book, error) { return load(c) }
			jsonOut, _ := cmd.Flags().GetBool("json")
			if !jsonOut && isInteractive() {
				model := newBookFeedSelectModel(summary, fetch).withBookDetails(c)
				result, err := runCoverProgram(model)
				if err != nil {
					return err
				}
				selected := result.(searchSelectModel)
				if selected.err != nil {
					return selected.err
				}
				if selected.selectedID == "" {
					return nil
				}
				dir, err := destDirFlag(cmd)
				if err != nil {
					return err
				}
				deliver := deliveryFlags(cmd)
				download := newDownloadModel(selected.selectedID, dir, c)
				download.autoKindle = selected.kindleShortcut
				return runDownload(download, deliver, cmd)
			}

			books, err := fetch()
			if err != nil {
				return err
			}
			if jsonOut {
				return printJSON(downloadableBooks(books))
			}
			if len(books) == 0 {
				lipgloss.Fprintln(cmd.OutOrStdout(), "No books found.")
				return nil
			}
			lipgloss.Fprintf(cmd.OutOrStdout(), "%s · %d books\n\n", strings.TrimPrefix(summary, "Browse "), len(books))
			printBookTable(cmd.OutOrStdout(), books)
			lipgloss.Fprintln(cmd.OutOrStdout(), "Use --json for full titles and metadata.")
			return nil
		},
	}
	cmd.Flags().Bool("json", false, "Print books as JSON")
	addDestDirFlag(cmd)
	addDeliveryFlags(cmd)
	return cmd
}

// Some feeds encode punctuation as HTML entities, even in plain-text titles.
// Clean the decoded text again because numeric references can encode controls.
func bookLabel(s string) string {
	if !strings.Contains(s, "&") || !strings.Contains(s, ";") {
		return s
	}
	return safeText(html.UnescapeString(s))
}

func bookListCells(b zlib.Book) (title, authors string) {
	return bookCell(bookLabel(b.Name)), bookCell(bookLabel(strings.Join(b.Authors, ", ")))
}

func printBookTable(out io.Writer, books []zlib.Book) {
	rows := make([][]string, 0, len(books))
	for i, book := range books {
		title, authors := bookListCells(book)
		rows = append(rows, []string{
			fmt.Sprintf("%d", i+1), bookCommandID(book),
			runewidth.Truncate(title, 50, "…"),
			runewidth.Truncate(authors, 24, "…"),
		})
	}
	t := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(currentTheme.Accent)).
		StyleFunc(func(row, col int) lipgloss.Style { return lipgloss.NewStyle().Padding(0, 1) }).
		Headers("#", "ID", "Title", "Author").
		Rows(rows...)
	lipgloss.Fprintln(out, t)
}
