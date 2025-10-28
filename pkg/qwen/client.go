package qwen

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Client struct {
	APIKey string
	APIURL string
	Model  string
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Request struct {
	Model string `json:"model"`
	Input struct {
		Messages []Message `json:"messages"`
	} `json:"input"`
	Parameters struct {
		ResultFormat string `json:"result_format"`
	} `json:"parameters"`
}

type Response struct {
	Output struct {
		Text    string `json:"text"`
		Choices []struct {
			Message Message `json:"message"`
		} `json:"choices"`
	} `json:"output"`
	Usage struct {
		TotalTokens int `json:"total_tokens"`
	} `json:"usage"`
	RequestID string `json:"request_id"`
}

func NewClient(apiKey, apiURL, model string) *Client {
	return &Client{
		APIKey: apiKey,
		APIURL: apiURL,
		Model:  model,
	}
}

func (c *Client) GenerateSQL(userQuery string, schema string, dbType string) (string, error) {
	// 数据库类型映射
	dbTypeMap := map[string]string{
		"mysql":      "MySQL",
		"postgresql": "PostgreSQL",
		"clickhouse": "ClickHouse",
		"sqlite":     "SQLite",
		"oracle":     "Oracle",
		"sqlserver":  "SQL Server",
	}

	dbTypeName := dbTypeMap[dbType]
	if dbTypeName == "" {
		dbTypeName = "MySQL" // 默认MySQL
	}

	// 构建系统提示
	systemPrompt := fmt.Sprintf(`你是一个SQL专家。根据用户提供的表结构和需求，生成相应的SQL查询语句。

数据库类型：%s

要求：
1. 只输出SQL语句，不要有其他解释
2. 确保SQL语句符合%s的语法规范
3. 根据表结构使用正确的表名和字段名
4. 如果需求不明确，生成最合理的SQL语句
5. 注意不同数据库的语法差异（如日期函数、字符串拼接、分页语法等）

表结构：
%s`, dbTypeName, dbTypeName, schema)

	// 构建请求
	req := Request{
		Model: c.Model,
	}
	req.Input.Messages = []Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userQuery},
	}
	req.Parameters.ResultFormat = "message"

	// 序列化请求
	jsonData, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("序列化请求失败: %w", err)
	}

	// 创建HTTP请求
	httpReq, err := http.NewRequest("POST", c.APIURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("创建HTTP请求失败: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.APIKey)

	// 发送请求
	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("API返回错误: %s, 响应: %s", resp.Status, string(body))
	}

	// 解析响应
	var response Response
	if err := json.Unmarshal(body, &response); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err)
	}

	// 提取SQL语句
	if len(response.Output.Choices) > 0 {
		return response.Output.Choices[0].Message.Content, nil
	}

	return "", fmt.Errorf("未获取到有效响应")
}
