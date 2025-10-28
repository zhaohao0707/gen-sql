.PHONY: run build clean install help

# 默认目标
.DEFAULT_GOAL := help

# 帮助信息
help:
	@echo "可用的命令:"
	@echo "  make install   - 安装依赖"
	@echo "  make run       - 运行应用"
	@echo "  make build     - 编译应用"
	@echo "  make clean     - 清理编译文件"

# 安装依赖
install:
	@echo "正在安装依赖..."
	go mod download
	go mod tidy
	@echo "依赖安装完成!"

# 运行应用
run:
	@echo "正在启动应用..."
	go run main.go

# 编译应用
build:
	@echo "正在编译应用..."
	go build -o bin/gen-sql main.go
	@echo "编译完成! 可执行文件: bin/gen-sql"

# 清理编译文件
clean:
	@echo "正在清理..."
	rm -rf bin/
	@echo "清理完成!"

