package server

import "docgen/internal/version"

func openAPISpec() map[string]any {
	ref := func(name string) map[string]any {
		return map[string]any{"$ref": "#/components/schemas/" + name}
	}
	jsonBody := func(schema map[string]any) map[string]any {
		return map[string]any{
			"required": true,
			"content":  map[string]any{"application/json": map[string]any{"schema": schema}},
		}
	}
	ok := func(desc string) map[string]any {
		return map[string]any{"description": desc}
	}

	return map[string]any{
		"openapi": "3.1.0",
		"info": map[string]any{
			"title":       "docgen API",
			"version":     version.Version,
			"description": "本地 Word 模板解析、表单 schema 与回填 API。",
		},
		"servers": []any{map[string]any{"url": "http://127.0.0.1:8787"}},
		"paths": map[string]any{
			"/api/health": map[string]any{
				"get": map[string]any{
					"summary": "健康检查", "responses": map[string]any{"200": ok("服务信息")},
				},
			},
			"/api/templates": map[string]any{
				"get": map[string]any{
					"summary": "模板列表", "responses": map[string]any{"200": ok("模板数组")},
				},
				"post": map[string]any{
					"summary": "上传模板",
					"requestBody": map[string]any{
						"required": true,
						"content": map[string]any{
							"multipart/form-data": map[string]any{
								"schema": map[string]any{
									"type": "object",
									"properties": map[string]any{
										"files": map[string]any{"type": "array", "items": map[string]any{"type": "string", "format": "binary"}},
									},
								},
							},
						},
					},
					"responses": map[string]any{"201": ok("上传结果"), "422": ref("Error")},
				},
			},
			"/api/templates/{id}": map[string]any{
				"parameters": []any{map[string]any{
					"name": "id", "in": "path", "required": true,
					"schema": map[string]any{"type": "string"},
				}},
				"get":    map[string]any{"summary": "模板详情", "responses": map[string]any{"200": ok("模板"), "404": ref("Error")}},
				"delete": map[string]any{"summary": "删除模板", "responses": map[string]any{"200": ok("删除成功"), "404": ref("Error")}},
			},
			"/api/schemas/merge": map[string]any{
				"post": map[string]any{
					"summary":     "合并多模板字段",
					"requestBody": jsonBody(ref("MergeRequest")),
					"responses":   map[string]any{"200": ok("合并结果"), "422": ref("Error")},
				},
			},
			"/api/docs": map[string]any{
				"get": map[string]any{"summary": "内嵌文档目录", "responses": map[string]any{"200": ok("文档列表")}},
			},
			"/api/docs/{id}": map[string]any{
				"parameters": []any{map[string]any{
					"name": "id", "in": "path", "required": true,
					"schema": map[string]any{"type": "string"},
				}},
				"get": map[string]any{"summary": "文档 Markdown + HTML", "responses": map[string]any{"200": ok("文档"), "404": ref("Error")}},
			},
			"/api/renders": map[string]any{
				"post": map[string]any{
					"summary":     "渲染 docx / 批量 zip",
					"requestBody": jsonBody(ref("RenderRequest")),
					"responses": map[string]any{
						"200": map[string]any{
							"description": "单模板返回 docx，多模板返回 zip",
							"content": map[string]any{
								"application/vnd.openxmlformats-officedocument.wordprocessingml.document": map[string]any{"schema": map[string]any{"type": "string", "format": "binary"}},
								"application/zip": map[string]any{"schema": map[string]any{"type": "string", "format": "binary"}},
							},
						},
						"422": ref("Error"),
					},
				},
			},
		},
		"components": map[string]any{
			"securitySchemes": map[string]any{
				"bearerAuth": map[string]any{"type": "http", "scheme": "bearer"},
			},
			"schemas": map[string]any{
				"Error": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"ok":      map[string]any{"type": "boolean"},
						"code":    map[string]any{"type": "string"},
						"message": map[string]any{"type": "string"},
						"details": map[string]any{},
					},
				},
				"MergeRequest": map[string]any{
					"type":     "object",
					"required": []any{"templateIds"},
					"properties": map[string]any{
						"templateIds": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
					},
				},
				"RenderRequest": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"templateId":  map[string]any{"type": "string"},
						"templateIds": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
						"values":      map[string]any{"type": "object", "additionalProperties": true},
					},
				},
			},
		},
	}
}
