# 智能SQL生成器

基于千问AI的智能SQL查询生成工具。用户只需用自然语言描述需求，系统自动生成对应的SQL语句。

## ✨ 特性

- 🤖 基于千问AI大模型，智能理解查询需求
- 📋 支持导入和管理数据库表结构
- 💬 自然语言转SQL，简单易用
- 🎨 现代化UI设计，良好的用户体验
- 🚀 Go语言后端，性能优秀
- 📱 响应式设计，支持移动端

## 📦 技术栈

**后端：**
- Go 1.21+
- Gin Web框架
- 千问API (通义千问)

**前端：**
- HTML5
- CSS3
- Vanilla JavaScript

## 🚀 快速开始

### 1. 前置要求

- Go 1.21或更高版本
- 千问API密钥 (从[阿里云百炼平台](https://bailian.console.aliyun.com/)获取)

### 2. 安装依赖

```bash
go mod download
```

### 3. 配置

编辑 `config.yaml` 文件，填入你的千问API密钥：

```yaml
qwen:
  api_key: "your_api_key_here"  # 替换为你的千问API密钥
  api_url: "https://dashscope.aliyuncs.com/api/v1/services/aigc/text-generation/generation"
  model: "qwen-turbo"  # 可选: qwen-turbo, qwen-plus, qwen-max

server:
  port: 8080
  host: "0.0.0.0"
```

或者使用环境变量：

```bash
export QWEN_API_KEY="your_api_key_here"
```

### 4. 运行

```bash
go run main.go
```

服务将在 `http://localhost:8080` 启动。

### 5. 使用

1. 打开浏览器访问 `http://localhost:8080`
2. 点击"导入表结构"按钮，输入或粘贴你的数据库表结构
3. 在查询输入框中用自然语言描述你的需求
4. 点击"生成SQL"按钮，获取生成的SQL语句
5. 可以复制SQL语句到你的数据库工具中使用

## 📝 使用示例

### 导入表结构

```sql
CREATE TABLE users (
    id INT PRIMARY KEY AUTO_INCREMENT,
    username VARCHAR(50) NOT NULL,
    email VARCHAR(100),
    age INT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE orders (
    id INT PRIMARY KEY AUTO_INCREMENT,
    user_id INT,
    product_name VARCHAR(100),
    total_amount DECIMAL(10,2),
    status VARCHAR(20),
    order_date TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id)
);
```

### 查询需求示例

- "查询所有用户的用户名和邮箱"
- "统计每个用户的订单数量"
- "查找总金额超过1000元的订单"
- "获取最近7天注册的用户"
- "查询年龄在20-30岁之间的用户"
- "统计每个状态的订单数量"

## 🛠️ 项目结构

```
gen-sql/
├── main.go              # 程序入口
├── config.yaml          # 配置文件
├── go.mod              # Go依赖管理
├── pkg/
│   ├── api/            # API处理器
│   │   └── handler.go
│   ├── config/         # 配置管理
│   │   └── config.go
│   └── qwen/           # 千问API客户端
│       └── client.go
└── web/
    ├── index.html      # 前端页面
    └── static/
        ├── style.css   # 样式文件
        └── app.js      # 前端脚本
```

## 🔧 API接口

### 1. 上传表结构

```http
POST /api/upload-schema
Content-Type: application/json

{
  "schema": "CREATE TABLE users (...)"
}
```

### 2. 生成SQL

```http
POST /api/generate-sql
Content-Type: application/json

{
  "query": "查询所有用户"
}
```

### 3. 获取当前表结构

```http
GET /api/schema
```

## 🎯 开发计划

- [ ] 支持多数据库类型（MySQL、PostgreSQL、SQLite等）
- [ ] SQL语句验证和优化建议
- [ ] 查询历史记录
- [ ] 导出SQL脚本文件
- [ ] 用户认证和权限管理
- [ ] SQL执行预览（只读模式）

## ⚠️ 注意事项

1. **API密钥安全**：不要将API密钥提交到版本控制系统
2. **生成的SQL需要审查**：虽然AI生成的SQL通常是正确的，但在生产环境使用前请仔细审查
3. **表结构准确性**：提供准确完整的表结构能获得更好的SQL生成质量

## 📄 许可证

MIT License

## 🤝 贡献

欢迎提交Issue和Pull Request！

## 📧 联系方式

如有问题或建议，请提交Issue。

---

**Powered by 千问AI • 2025**

