package cmd

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/shurcooL/githubv4"
	"github.com/spf13/cobra"
	"golang.org/x/oauth2"
)

// フラグ変数の定義
var (
	repoName  string
	startDate string
	endDate   string
)

// GraphQLクエリの構造体定義
// searchクエリを使用して、条件に合うPRを取得します
type prQuery struct {
	Search struct {
		PageInfo struct {
			HasNextPage githubv4.Boolean
			EndCursor   githubv4.String
		}
		Nodes []struct {
			PullRequest struct {
				CreatedAt time.Time
				MergedAt  time.Time
				Title     githubv4.String
				Url       githubv4.String
			} `graphql:"... on PullRequest"`
		}
	} `graphql:"search(query: $query, type: ISSUE, first: 100, after: $cursor)"`
}

var ghprtimeCmd = &cobra.Command{
	Use:   "ghprtime",
	Short: "Calculate average PR merge time",
	Long:  `Get Pull Requests from a specified repository and period, then calculate the average time from creation to merge.`,
	Run: func(cmd *cobra.Command, args []string) {
		runGetPRTime()
	},
}

func init() {
	rootCmd.AddCommand(ghprtimeCmd)

	// フラグの設定
	ghprtimeCmd.Flags().StringVarP(&repoName, "repo", "r", "", "Repository name (e.g., owner/repo) [Required]")
	ghprtimeCmd.Flags().StringVarP(&startDate, "startdate", "s", "", "Start date (yyyymmdd) [Required]")
	ghprtimeCmd.Flags().StringVarP(&endDate, "enddate", "e", "", "End date (yyyymmdd) [Required]")

	// 必須フラグの指定
	ghprtimeCmd.MarkFlagRequired("repo")
	ghprtimeCmd.MarkFlagRequired("startdate")
	ghprtimeCmd.MarkFlagRequired("enddate")
}

func runGetPRTime() {
	// 1. GitHub Tokenの確認
	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		log.Fatal("Error: GITHUB_TOKEN environment variable is not set.")
	}

	// 2. 日付のパースとフォーマット変換 (yyyymmdd -> YYYY-MM-DD)
	layoutIn := "20060102"
	startT, err := time.Parse(layoutIn, startDate)
	if err != nil {
		log.Fatalf("Error parsing startdate: %v", err)
	}
	endT, err := time.Parse(layoutIn, endDate)
	if err != nil {
		log.Fatalf("Error parsing enddate: %v", err)
	}

	// 検索用フォーマット (YYYY-MM-DD)
	layoutQuery := "2006-01-02"
	searchDateQuery := fmt.Sprintf("%s..%s", startT.Format(layoutQuery), endT.Format(layoutQuery))

	// 3. GitHub Clientの初期化
	src := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: token},
	)
	httpClient := oauth2.NewClient(context.Background(), src)
	client := githubv4.NewClient(httpClient)

	// 4. GraphQLクエリの実行 (ページネーション対応)
	var query prQuery
	variables := map[string]interface{}{
		"query":  githubv4.String(fmt.Sprintf("repo:%s is:pr is:merged created:%s", repoName, searchDateQuery)),
		"cursor": (*githubv4.String)(nil), // 最初はnil
	}

	var totalDuration time.Duration
	var prCount int

	fmt.Printf("Fetching PRs for %s between %s and %s...\n", repoName, startT.Format(layoutQuery), endT.Format(layoutQuery))

	for {
		err := client.Query(context.Background(), &query, variables)
		if err != nil {
			log.Fatalf("GitHub API Error: %v", err)
		}

		// 取得したPRの集計
		for _, node := range query.Search.Nodes {
			pr := node.PullRequest
			// MergedAtがゼロ値でないことを確認（クエリでis:merged指定しているため基本はあるはず）
			if !pr.MergedAt.IsZero() {
				duration := pr.MergedAt.Sub(pr.CreatedAt)
				totalDuration += duration
				prCount++
				// 各PRのタイトルと時間を表示
				fmt.Printf("- %s: %v\n", pr.Title, duration)
			}
		}

		// 次のページがあるか確認
		if !query.Search.PageInfo.HasNextPage {
			break
		}
		variables["cursor"] = githubv4.NewString(query.Search.PageInfo.EndCursor)
	}

	// 5. 結果の出力
	fmt.Println("------------------------------------------------")
	if prCount == 0 {
		fmt.Println("No merged PRs found in this period.")
	} else {
		averageDuration := totalDuration / time.Duration(prCount)
		fmt.Printf("Total PRs: %d\n", prCount)
		fmt.Printf("Average Merge Time: %v\n", averageDuration)

		// わかりやすく「時間」でも表示
		hours := int(averageDuration.Hours())
		minutes := int(averageDuration.Minutes()) % 60
		fmt.Printf("(Approx: %d hours %d minutes)\n", hours, minutes)
	}
}
