package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/mark8s/scaffold-go/generator"

	"github.com/spf13/cobra"
)

func NewGenerateCommand() *cobra.Command {
	var projectName string
	var outputDir string

	cmd := &cobra.Command{
		Use:   "generate",
		Short: "生成 Go 服务骨架",
		Long:  `生成一个包含 Gin、Zap、Viper、GORM 等组件的标准化 Go Web 服务项目。`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if projectName == "" {
				return fmt.Errorf("项目名称不能为空，请使用 -n 或 --name 指定项目名称")
			}

			// 如果没有指定输出目录，使用当前目录
			if outputDir == "" {
				outputDir = "."
			}

			// 创建项目目录
			projectPath := filepath.Join(outputDir, projectName)
			if _, err := os.Stat(projectPath); err == nil {
				return fmt.Errorf("目录 %s 已存在", projectPath)
			}

			fmt.Printf("正在生成项目: %s\n", projectName)
			fmt.Printf("输出目录: %s\n", projectPath)

			// 生成项目
			if err := generator.Generate(projectName, projectPath); err != nil {
				return fmt.Errorf("生成项目失败: %w", err)
			}

			fmt.Println("\n✅ 项目生成成功！")
			fmt.Printf("\n下一步操作:\n")
			fmt.Printf("  cd %s\n", projectName)
			fmt.Printf("  go mod tidy\n")
			fmt.Printf("  make run\n")

			return nil
		},
	}

	cmd.Flags().StringVarP(&projectName, "name", "n", "", "项目名称（必填）")
	cmd.Flags().StringVarP(&outputDir, "output", "o", "", "输出目录（默认为当前目录）")
	cmd.MarkFlagRequired("name")

	return cmd
}
