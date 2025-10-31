package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"text/template"
)

// ProjectData 包含项目生成所需的数据
type ProjectData struct {
	ProjectName string
	ModuleName  string
}

// Generate 生成项目骨架
func Generate(projectName, projectPath string) error {
	data := ProjectData{
		ProjectName: projectName,
		ModuleName:  projectName,
	}

	// 创建目录结构
	dirs := []string{
		"cmd/server",
		"internal/controller",
		"internal/service",
		"internal/model",
		"internal/dto",
		"internal/vo",
		"internal/router",
		"pkg/config",
		"pkg/database",
		"pkg/logger",
		"pkg/response",
		"configs",
	}

	for _, dir := range dirs {
		fullPath := filepath.Join(projectPath, dir)
		if err := os.MkdirAll(fullPath, 0755); err != nil {
			return fmt.Errorf("创建目录 %s 失败: %w", dir, err)
		}
	}

	// 生成文件
	files := map[string]string{
		"go.mod":                        goModTemplate,
		"main.go":                       mainTemplate,
		"cmd/server/server.go":          serverTemplate,
		"internal/controller/health.go": healthControllerTemplate,
		"internal/controller/user.go":   userControllerTemplate,
		"internal/service/user.go":      userServiceTemplate,
		"internal/model/user.go":        userModelTemplate,
		"internal/dto/user.go":          userDtoTemplate,
		"internal/vo/user.go":           userVoTemplate,
		"internal/router/router.go":     routerTemplate,
		"pkg/config/config.go":          configTemplate,
		"pkg/database/database.go":      databaseTemplate,
		"pkg/logger/logger.go":          loggerTemplate,
		"pkg/response/response.go":      responseTemplate,
		"configs/config.yaml":           configYamlTemplate,
		"configs/config.example.yaml":   configExampleYamlTemplate,
		".env.example":                  envExampleTemplate,
		".gitignore":                    gitignoreTemplate,
		"Dockerfile":                    dockerfileTemplate,
		".dockerignore":                 dockerignoreTemplate,
		"Makefile":                      makefileTemplate,
		"README.md":                     readmeTemplate,
	}

	for filename, tmplContent := range files {
		if err := generateFile(projectPath, filename, tmplContent, data); err != nil {
			return fmt.Errorf("生成文件 %s 失败: %w", filename, err)
		}
		fmt.Printf("  ✓ 创建文件: %s\n", filename)
	}

	return nil
}

// generateFile 生成单个文件
func generateFile(projectPath, filename, tmplContent string, data ProjectData) error {
	fullPath := filepath.Join(projectPath, filename)

	// 确保目录存在
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	// 解析模板
	tmpl, err := template.New(filename).Parse(tmplContent)
	if err != nil {
		return err
	}

	// 创建文件
	file, err := os.Create(fullPath)
	if err != nil {
		return err
	}
	defer file.Close()

	// 执行模板
	return tmpl.Execute(file, data)
}
