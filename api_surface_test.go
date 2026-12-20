// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：api_surface_test.go
// +----------------------------------------------------------------------

package liongo_test

import (
	"context"
	"mime/multipart"
	"net/http"

	liongo "github.com/darkerjoe/liongo/v8"
	"github.com/darkerjoe/liongo/v8/core"
)

// 这些编译期赋值用于冻结 v0.8.x 的关键 public API 签名。
var (
	_ func(liongo.Options) (*liongo.App, error)                                                = liongo.New
	_ func(string, map[string]any) (core.FileSystem, error)                                    = liongo.NewFileSystem
	_ func(core.FileSystem) http.FileSystem                                                    = liongo.HTTPFileSystem
	_ func(core.FileSystem) http.Handler                                                       = liongo.FileHandler
	_ func(core.FileSystem, liongo.HTTPUploadOptions) http.Handler                             = liongo.UploadHandler
	_ func(core.FileSystem, *multipart.FileHeader, core.UploadOptions) (*core.FileInfo, error) = liongo.SaveUpload
	_ func(core.FileSystem) (liongo.UploadManager, error)                                      = liongo.NewUploadManager
	_ func(string, core.FileSystem) core.MetricsCollector                                      = liongo.NewFileSystemCollector
	_ func(string, core.Cache) core.MetricsCollector                                           = liongo.NewCacheCollector
	_ func() *liongo.MetricsRegistry                                                           = liongo.NewMetricsRegistry
	_ func(string, map[string]any) (core.Cache, error)                                         = liongo.NewCache
	_ func(string, map[string]any) (core.Db, error)                                            = liongo.NewDb
	_ func(string) (*core.Config, error)                                                       = liongo.LoadConfig
	_ func(string, map[string]any) (core.Authorizer, error)                                    = liongo.NewAuthorizer
	_ func(bool) *liongo.TenantResolver                                                        = liongo.NewTenantResolver
	_ func(core.Session, liongo.AuthzSessionConfig) (core.Principal, error)                    = liongo.LoadPrincipal
	_ func(liongo.AuthzMiddlewareOptions, http.Handler) http.Handler                           = liongo.AuthzMiddleware
	_ func(context.Context) (core.AccessScope, error)                                          = liongo.ScopeFromContext
	_ func(liongo.AuthzAdminStore) http.Handler                                                = liongo.NewAuthzAdminHandler
	_ func(liongo.AuthzAdminGuardOptions, http.Handler) http.Handler                           = liongo.AuthzAdminMiddleware
)

// v1.0.0-rc public contracts.
var (
	_ core.Entry           = nil
	_ core.Dispatcher      = nil
	_ core.DispatchHandler = nil
	_ core.Invocation      = core.Invocation{}
	_ core.Reply           = core.Reply{}
	_ core.Route           = (*core.RouteSpec)(nil)
	_ core.Prioritized     = (*core.RouteSpec)(nil)
	_ core.BindingKeyer    = (*core.RouteSpec)(nil)
	_ core.Projector       = nil
	_ core.RouteRequest    = core.RouteRequest{}
	_ core.RouteMatch      = core.RouteMatch{}
)
