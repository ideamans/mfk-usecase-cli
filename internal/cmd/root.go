package cmd

import (
	"github.com/ideamans/go-llm-cli-kit/llmcmd"
	"github.com/spf13/cobra"
)

// PluginVersion はこのCLIのリリースバージョンです。
// plugins/mfk-usecase-cli/.claude-plugin/plugin.json の version と一致している
// ことをテストが、git タグと一致していることをリリースワークフローが検査します。
const PluginVersion = "0.1.0"

var (
	apiKey string
)

var rootCmd = &cobra.Command{
	Use:     "mfk-usecase",
	Short:   "マネーフォワードケッサイ CLIツール",
	Long:    "マネーフォワードケッサイAPIを操作するためのコマンドラインツール",
	Version: PluginVersion,
}

// Root は組み立て済みのコマンドツリーを実行せずに返します。
// カタログ生成器が Execute と同じ定義から生成するために使います。
func Root() *cobra.Command { return rootCmd }

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&apiKey, "api-key", "k", "", "マネーフォワードケッサイAPIキー（環境変数MFK_API_KEYより優先）")
	rootCmd.AddCommand(downloadInvoiceCmd)
	rootCmd.AddCommand(downloadInvoicesCmd)
	llmcmd.AddTo(rootCmd, LLMConfig())
}
