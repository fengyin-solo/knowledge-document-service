// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"knowledgebase/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	CreateUser(u *model.User) error
	GetUser(id string) (*model.User, error)
	GetUserByUsername(username string) (*model.User, error)
	ListUsers() []*model.User
	UpdateUser(u *model.User) error
	DeleteUser(id string) error

	CreateCategory(c *model.Category) error
	GetCategory(id string) (*model.Category, error)
	ListCategories() []*model.Category
	UpdateCategory(c *model.Category) error
	DeleteCategory(id string) error

	CreateDocument(d *model.Document) error
	GetDocument(id string) (*model.Document, error)
	ListDocuments() []*model.Document
	UpdateDocument(d *model.Document) error
	DeleteDocument(id string) error

	CreateTag(t *model.Tag) error
	GetTag(id string) (*model.Tag, error)
	GetTagByName(name string) (*model.Tag, error)
	ListTags() []*model.Tag
	UpdateTag(t *model.Tag) error
	DeleteTag(id string) error

	CreateVersion(v *model.Version) error
	GetVersion(id string) (*model.Version, error)
	ListVersions() []*model.Version
	DeleteVersion(id string) error

	CreateComment(c *model.Comment) error
	GetComment(id string) (*model.Comment, error)
	ListComments() []*model.Comment
	UpdateComment(c *model.Comment) error
	DeleteComment(id string) error
}
