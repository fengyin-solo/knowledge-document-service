# 知识库系统

纯 Go 标准库实现的知识库后端服务。

## 运行

```bash
cd origin
go run ./cmd/server
```

默认监听 `:8080`，可通过 `PORT` 或 `ADDR` 环境变量修改。

## API 概览

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/users | 创建用户 |
| GET | /api/users | 用户列表（支持 role/keyword 筛选） |
| GET | /api/users/{id} | 获取用户 |
| PUT | /api/users/{id} | 更新用户 |
| DELETE | /api/users/{id} | 删除用户 |
| POST | /api/categories | 创建目录 |
| GET | /api/categories | 目录列表（支持 parent_id/keyword 筛选） |
| GET | /api/categories/{id} | 获取目录 |
| PUT | /api/categories/{id} | 更新目录 |
| DELETE | /api/categories/{id} | 删除目录 |
| POST | /api/documents | 创建文档 |
| GET | /api/documents | 文档列表（支持 category_id/author_id/status/tag/keyword 筛选） |
| GET | /api/documents/{id} | 获取文档 |
| PUT | /api/documents/{id} | 更新文档（内容变更自动保存版本快照） |
| DELETE | /api/documents/{id} | 删除文档 |
| POST | /api/documents/{id}/transition | 文档状态流转（draft/published/archived） |
| POST | /api/documents/{id}/view | 增加文档浏览量 |
| POST | /api/tags | 创建标签 |
| GET | /api/tags | 标签列表（支持 keyword 筛选） |
| GET | /api/tags/{id} | 获取标签 |
| PUT | /api/tags/{id} | 更新标签 |
| DELETE | /api/tags/{id} | 删除标签 |
| GET | /api/versions | 版本列表（支持 document_id 筛选） |
| GET | /api/versions/{id} | 获取版本 |
| DELETE | /api/versions/{id} | 删除版本 |
| POST | /api/comments | 创建评论/回复 |
| GET | /api/comments | 评论列表（支持 document_id/author_id/status/parent_id/keyword 筛选） |
| GET | /api/comments/{id} | 获取评论 |
| PUT | /api/comments/{id} | 更新评论 |
| DELETE | /api/comments/{id} | 删除评论 |
| GET | /api/stats/overview | 统计概览（文档/用户/分类/标签/评论总数，按状态/分类/作者分组，浏览量 TOP5，标签计数） |

所有列表接口均支持 `?page=` 与 `?size=` 分页。
