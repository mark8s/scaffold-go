package main

import (
	"fmt"
	"os"

	"github.com/mark8s/scaffold-go/cmd"

	"github.com/spf13/cobra"
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "scaffold-go",
		Short: "一键生成标准化的 Go 服务骨架",
		Long:  `scaffold-go 是一个命令行工具，用于快速生成包含 Gin、Zap、Viper、GORM 等组件的标准化 Go Web 服务项目。`,
	}

	rootCmd.AddCommand(cmd.NewGenerateCommand())

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
