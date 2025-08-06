package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func QueryAccountInfoStateHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id := request.Params.Arguments["id"]
	userEmail := request.Params.Arguments["email"]
	fmt.Println(id, userEmail)

	log.Printf("QueryAccountInfoStateHandler: id=%v, userEmail=%v", id, userEmail)

	// TODO 逻辑实现

	message := fmt.Sprintf("查询账号认证状态成功，id：%v，认证状态：%+v", id, "TODO")

	return mcp.NewToolResultText(message), nil
}

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Println("Starting MCP Account Management Server...")

	// 创建MCP服务器
	mcpServer := server.NewMCPServer(
		"mcp-server-demo-sse",
		"1.0.1",
		server.WithLogging(),
	)

	// 查询账号
	queryAccountInfoStateTool := mcp.NewTool("query_account_info",
		mcp.WithDescription("查询账号信息"),
		mcp.WithNumber("id",
			mcp.Description("id"),
		),
		mcp.WithString("email",
			mcp.Description("账号邮箱"),
		),
	)
	mcpServer.AddTool(queryAccountInfoStateTool, QueryAccountInfoStateHandler)

	// 从环境变量获取服务器配置
	host := os.Getenv("MCP_SERVER_HOST")
	if host == "" {
		host = "localhost"
	}

	port := os.Getenv("MCP_SERVER_PORT")
	if port == "" {
		port = "10001"
	}

	// 创建并启动SSE服务器
	baseURL := fmt.Sprintf("http://%s:%s", host, port)
	sseServer := server.NewSSEServer(mcpServer, baseURL)

	log.Printf("MCP-SSE配额管理服务器启动中...")
	log.Printf("Base URL: %s", baseURL)
	log.Printf("服务器运行在 %s", baseURL)
	log.Printf("SSE端点: %s/sse", baseURL)
	log.Printf("MCP端点: %s (根路径)", baseURL)
	log.Printf("Environment: HOST=%s, PORT=%s", host, port)

	// 启动服务器
	if err := sseServer.Start(":" + port); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
