package api

import (
	"net/http"
	"sync"

	"gen-sql/pkg/config"
	"gen-sql/pkg/qwen"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	qwenClient *qwen.Client
	schema     string
	dbType     string // 数据库类型：mysql, postgresql, clickhouse等
	schemaMu   sync.RWMutex
}

func NewHandler(cfg *config.Config) *Handler {
	return &Handler{
		qwenClient: qwen.NewClient(cfg.Qwen.APIKey, cfg.Qwen.APIURL, cfg.Qwen.Model),
	}
}

// GenerateSQLRequest 生成SQL请求
type GenerateSQLRequest struct {
	Query string `json:"query" binding:"required"`
}

// GenerateSQLResponse 生成SQL响应
type GenerateSQLResponse struct {
	SQL   string `json:"sql"`
	Error string `json:"error,omitempty"`
}

// UploadSchemaRequest 上传表结构请求
type UploadSchemaRequest struct {
	Schema string `json:"schema" binding:"required"`
	DBType string `json:"db_type"` // 数据库类型：mysql, postgresql, clickhouse
}

// GenerateSQL 生成SQL接口
func (h *Handler) GenerateSQL(c *gin.Context) {
	var req GenerateSQLRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误: " + err.Error()})
		return
	}

	// 获取当前表结构和数据库类型
	h.schemaMu.RLock()
	schema := h.schema
	dbType := h.dbType
	h.schemaMu.RUnlock()

	if schema == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请先上传表结构"})
		return
	}

	// 调用千问API生成SQL
	sql, err := h.qwenClient.GenerateSQL(req.Query, schema, dbType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成SQL失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, GenerateSQLResponse{
		SQL: sql,
	})
}

// UploadSchema 上传表结构接口
func (h *Handler) UploadSchema(c *gin.Context) {
	var req UploadSchemaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误: " + err.Error()})
		return
	}

	// 默认数据库类型为mysql
	dbType := req.DBType
	if dbType == "" {
		dbType = "mysql"
	}

	// 保存表结构和数据库类型
	h.schemaMu.Lock()
	h.schema = req.Schema
	h.dbType = dbType
	h.schemaMu.Unlock()

	c.JSON(http.StatusOK, gin.H{"message": "表结构上传成功", "db_type": dbType})
}

// GetSchema 获取当前表结构
func (h *Handler) GetSchema(c *gin.Context) {
	h.schemaMu.RLock()
	schema := h.schema
	dbType := h.dbType
	h.schemaMu.RUnlock()

	if dbType == "" {
		dbType = "mysql"
	}

	c.JSON(http.StatusOK, gin.H{"schema": schema, "db_type": dbType})
}
