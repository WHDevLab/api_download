package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	// 设置为生产模式
	if os.Getenv("GIN_MODE") != "debug" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 创建默认路由引擎
	r := gin.Default()

	// 代理下载接口 - 使用GET方法
	r.GET("/download/proxy", proxyHandler)

	// 启动服务器
	port := "3333"
	log.Printf("服务器启动在端口 %s\n", port)
	log.Fatal(r.Run(":" + port))
}

// 代理下载处理函数
func proxyHandler(c *gin.Context) {
	// 从URL参数获取远程资源URL
	targetURL := c.Query("url")

	if targetURL == "" {
		c.Status(http.StatusBadRequest)
		c.Writer.WriteString("错误: 缺少URL参数")
		return
	}

	// 验证URL有效性
	_, err := url.ParseRequestURI(targetURL)
	if err != nil {
		c.Status(http.StatusBadRequest)
		c.Writer.WriteString(fmt.Sprintf("错误: 无效的URL - %v", err))
		return
	}

	// 创建HTTP客户端并设置超时
	client := &http.Client{Timeout: 30 * time.Second}

	// 创建请求
	req, err := http.NewRequest("GET", targetURL, nil)
	if err != nil {
		c.Status(http.StatusInternalServerError)
		c.Writer.WriteString(fmt.Sprintf("错误: 创建请求失败 - %v", err))
		return
	}

	// 设置常见请求头，模拟浏览器行为
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")

	// 发送请求
	resp, err := client.Do(req)
	if err != nil {
		c.Status(http.StatusInternalServerError)
		c.Writer.WriteString(fmt.Sprintf("错误: 请求远程资源失败 - %v", err))
		return
	}
	defer resp.Body.Close()

	// 检查响应状态
	if resp.StatusCode != http.StatusOK {
		c.Status(http.StatusInternalServerError)
		c.Writer.WriteString(fmt.Sprintf("错误: 远程服务器返回 %d 状态码", resp.StatusCode))
		return
	}

	// 尝试从Content-Disposition头或URL中提取文件名
	filename := extractFilename(targetURL, resp.Header.Get("Content-Disposition"))

	// 设置响应头
	c.Writer.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	if contentType := resp.Header.Get("Content-Type"); contentType != "" {
		if contentType == "image/webp" {
			contentType = "image/jpg"
		}
		c.Writer.Header().Set("Content-Type", contentType)
	}

	// 流式传输响应内容到客户端
	_, err = io.Copy(c.Writer, resp.Body)
	if err != nil {
		log.Printf("错误: 复制响应内容失败 - %v", err)
	}
}

// 从URL和Content-Disposition头提取文件名
func extractFilename(urlStr, contentDisposition string) string {
	// 优先从Content-Disposition中提取
	if contentDisposition != "" {
		// 格式可能是 "attachment; filename=example.zip"
		if strings.Contains(contentDisposition, "filename=") {
			parts := strings.Split(contentDisposition, "filename=")
			if len(parts) > 1 {
				filename := strings.Trim(parts[1], `" '`)
				if filename != "" {
					return filename
				}
			}
		}
	}

	// 从URL路径中提取
	u, err := url.Parse(urlStr)
	if err != nil {
		return "file.bin"
	}

	// 获取路径部分并提取最后一段
	path := u.Path
	if path == "" {
		return "file.bin"
	}

	// 提取文件名部分
	filename := filepath.Base(path)
	if filename == "" || filename == "." || filename == ".." {
		return "file.bin"
	}

	return filename
}
