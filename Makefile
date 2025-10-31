.PHONY: build install test clean run help

# 项目名称
BINARY_NAME=scaffold-go

# Go 参数
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOMOD=$(GOCMD) mod

# 构建
build:
	$(GOBUILD) -o $(BINARY_NAME) -v

# 安装到系统
install: build
	@echo "安装 $(BINARY_NAME) 到 /usr/local/bin/ ..."
	@sudo mv $(BINARY_NAME) /usr/local/bin/
	@echo "安装完成！现在可以在任何地方使用 $(BINARY_NAME) 命令。"

# 测试
test:
	$(GOTEST) -v ./...

# 运行（生成一个测试项目）
run: build
	./$(BINARY_NAME) generate -n test-project

# 清理
clean:
	rm -f $(BINARY_NAME)
	rm -rf test-project

# 下载依赖
deps:
	$(GOMOD) download
	$(GOMOD) tidy

# 帮助
help:
	@echo "可用命令:"
	@echo "  make build    - 编译项目"
	@echo "  make install  - 编译并安装到系统"
	@echo "  make test     - 运行测试"
	@echo "  make run      - 编译并生成测试项目"
	@echo "  make clean    - 清理构建文件"
	@echo "  make deps     - 下载依赖"

