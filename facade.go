// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 对外门面: 转发组件工厂函数 + 导出必需类型
// +----------------------------------------------------------------------
package liongo

import (
	"cmp"
	"context"
	"github.com/darkerjoe/liongo/internal/entry/api"
	"log/slog"
	"mime/multipart"
	"net/http"

	"github.com/darkerjoe/liongo/core"
	authzadmin "github.com/darkerjoe/liongo/internal/authz/admin"
	authzfield "github.com/darkerjoe/liongo/internal/authz/field"
	authzmiddleware "github.com/darkerjoe/liongo/internal/authz/middleware"
	_ "github.com/darkerjoe/liongo/internal/authz/mysql"
	authzretention "github.com/darkerjoe/liongo/internal/authz/retention"
	authzscope "github.com/darkerjoe/liongo/internal/authz/scope"
	authzsess "github.com/darkerjoe/liongo/internal/authz/session"
	authztenant "github.com/darkerjoe/liongo/internal/authz/tenant"
	cfgpkg "github.com/darkerjoe/liongo/internal/config"
	"github.com/darkerjoe/liongo/internal/db"
	"github.com/darkerjoe/liongo/internal/db/condition"
	_ "github.com/darkerjoe/liongo/internal/db/postgres"
	_ "github.com/darkerjoe/liongo/internal/db/sqlite"
	_ "github.com/darkerjoe/liongo/internal/db/sqlserver"
	fhttp "github.com/darkerjoe/liongo/internal/filesystem/httpfs"
	fupload "github.com/darkerjoe/liongo/internal/filesystem/upload"
	"github.com/darkerjoe/liongo/internal/logger"
	imagex "github.com/darkerjoe/liongo/internal/media/imagex"
	notifierAlert "github.com/darkerjoe/liongo/internal/notifier/alert"
	notifierQueue "github.com/darkerjoe/liongo/internal/notifier/queue"
	"github.com/darkerjoe/liongo/internal/observability/collector"
	obsOtel "github.com/darkerjoe/liongo/internal/observability/otel"
	obsPrometheus "github.com/darkerjoe/liongo/internal/observability/prometheus"
	"github.com/darkerjoe/liongo/internal/router"
	"github.com/darkerjoe/liongo/internal/x/redisx"
)

// LoadConfig 读取配置目录；dir 为空时按当前目录的 configs 加载。
func LoadConfig(dir string) (*core.Config, error) {
	result, err := cfgpkg.Load(cfgpkg.Options{ConfigDir: dir})
	if err != nil {
		return nil, err
	}
	return result.Config, nil
}

// InitConfig 写入默认配置模板；force 为 false 时不覆盖已有文件。
func InitConfig(dir string, force bool) error {
	return cfgpkg.WriteTemplates(dir, force)
}

// NewFileSystem 选择并实例化文件系统驱动。
func NewFileSystem(name string, config map[string]any) (core.FileSystem, error) {
	return core.NewFileSystem(name, config)
}

// NewAuthorizer 创建权限驱动；mysql 驱动需要 config["__db"]。
func NewAuthorizer(name string, config map[string]any) (core.Authorizer, error) {
	return core.NewAuthorizer(name, config)
}

// NewTenantResolver 创建租户解析器；allowDomain 表示允许服务端域名映射作为默认租户。
func NewTenantResolver(allowDomain bool) *TenantResolver {
	return &TenantResolver{AllowDomain: allowDomain}
}

// AuthzAdminStore 权限管理 API 存储契约。
type AuthzAdminStore = authzadmin.Store

// AuthzSessionConfig Session Principal 字段名。
type AuthzSessionConfig = authzsess.Config

// LoadPrincipal 从服务端 Session 读取 Principal。
func LoadPrincipal(session core.Session, config AuthzSessionConfig) (core.Principal, error) {
	return authzsess.Load(session, config)
}

// NewAuthzAdminHandler 创建权限管理 API；必须由管理员授权中间件保护。
func NewAuthzAdminHandler(store AuthzAdminStore) http.Handler {
	return authzadmin.New(store)
}

// AuthzAdminGuardOptions 配置管理 API 鉴权。
type AuthzAdminGuardOptions = authzadmin.GuardOptions

// AuthzAdminMiddleware 保护管理 API；默认 action=authz:admin。
func AuthzAdminMiddleware(opts AuthzAdminGuardOptions, next http.Handler) http.Handler {
	return authzadmin.Middleware(opts, next)
}

// AuthzMiddlewareOptions 授权中间件配置。
type AuthzMiddlewareOptions = authzmiddleware.Options

// AuthzMiddleware 包装 HTTP handler；失败关闭。
func AuthzMiddleware(opts AuthzMiddlewareOptions, next http.Handler) http.Handler {
	return authzmiddleware.Handler(opts, next)
}

// ScopeFromContext 读取行级 scope；缺失/拒绝返回错误。
func ScopeFromContext(ctx context.Context) (core.AccessScope, error) {
	return authzscope.FromContext(ctx)
}

// AccessWhere 把 scope 合并到查询条件。
func AccessWhere(scope core.AccessScope, where map[string]any) (map[string]any, error) {
	return authzscope.ApplyWhere(scope, where)
}

// FieldsFromContext 读取字段级权限；缺失/拒绝返回错误。
func FieldsFromContext(ctx context.Context) (core.FieldSet, error) {
	return authzfield.FromContext(ctx)
}

// FieldReadAllowed / FieldWriteAllowed 字段白名单判断。
func FieldReadAllowed(fields core.FieldSet, name string) bool {
	return authzfield.ReadAllowed(fields, name)
}

func FieldWriteAllowed(fields core.FieldSet, name string) bool {
	return authzfield.WriteAllowed(fields, name)
}

// FilterFields 只保留允许读取的 key。
func FilterFields(fields core.FieldSet, values map[string]any) map[string]any {
	return authzfield.FilterMap(fields, values)
}

// RequireFieldWrite 校验待写字段全部允许。
func RequireFieldWrite(fields core.FieldSet, names []string) error {
	return authzfield.RequireWrite(fields, names)
}

// 权限门面类型。
type (
	Principal            = core.Principal
	Subject              = core.Subject
	Resource             = core.Resource
	AuthzRequest         = core.AuthzRequest
	AccessScope          = core.AccessScope
	FieldSet             = core.FieldSet
	Decision             = core.Decision
	Authorizer           = core.Authorizer
	PolicyAdmin          = core.PolicyAdmin
	ResourceLister       = core.ResourceLister
	AuditSink            = core.AuditSink
	AuditPruner          = core.AuditPruner
	DecisionRecord       = core.DecisionRecord
	Grant                = core.Grant
	TenantResolver       = authztenant.Resolver
	TenantInput          = authztenant.Input
	AuthzRetentionPolicy = authzretention.Policy
)

// 入口门面类型。
type (
	Entry           = core.Entry
	EntryFactory    = core.EntryFactory
	Dispatcher      = core.Dispatcher
	DispatchHandler = core.DispatchHandler
	Invocation      = core.Invocation
	Reply           = core.Reply

	// HTTP 兼容别名：实现位于 internal/entry/api，不新增公共 apientry 包。
	Request         = api.Request
	Response        = api.Response
	Handler         = api.Handler
	Middleware      = api.Middleware
	AspectHandler   = api.AspectHandler
	RouteArgs       = api.RouteArgs
	RouteOptions    = api.RouteOptions
	Router          = api.Router
	RequestFactory  = api.RequestFactory
	ResponseFactory = api.ResponseFactory
	RouterFactory   = api.RouterFactory
)

// RegisterEntry 注册入口驱动。
func RegisterEntry(name string, factory core.EntryFactory) {
	core.RegisterEntry(name, factory)
}

// NewEntry 按名称创建入口驱动。
func NewEntry(name string, config map[string]any) (core.Entry, error) {
	return core.NewEntry(name, config)
}

// NewFileSystemCollector 创建 FileSystem 指标采集器。
func NewFileSystemCollector(driver string, fs core.FileSystem) core.MetricsCollector {
	return collector.NewFileSystem(driver, fs)
}

// NewCacheCollector 创建 Cache 指标采集器。
func NewCacheCollector(driver string, cache core.Cache) core.MetricsCollector {
	return collector.NewCache(driver, cache)
}

// FileSystemStats / FileSystemStatsProvider 文件系统累计统计。
type (
	FileSystemStats            = core.FileSystemStats
	FileSystemStatsProvider    = core.FileSystemStatsProvider
	FileSystemDurationProvider = core.FileSystemDurationProvider
)

// HTTPFileSystem 返回只读 http.FileSystem 适配器。
func HTTPFileSystem(fs core.FileSystem) http.FileSystem {
	return fhttp.New(fs)
}

// FileHandler 返回只读文件下载 handler。
func FileHandler(fs core.FileSystem) http.Handler {
	return http.FileServer(HTTPFileSystem(fs))
}

// HTTPUploadOptions 上传 handler 配置。
type HTTPUploadOptions = fhttp.UploadOptions

// UploadHandler 返回 multipart 上传 handler；不包含鉴权。
func UploadHandler(fs core.FileSystem, opts HTTPUploadOptions) http.Handler {
	return fhttp.UploadHandler(fs, opts)
}

// UploadOptions 文件上传配置。
type UploadOptions = core.UploadOptions

// SaveUpload 将 multipart 文件保存到 FileSystem。
func SaveUpload(fs core.FileSystem, file *multipart.FileHeader, opts UploadOptions) (*core.FileInfo, error) {
	return fupload.SaveUpload(fs, file, opts)
}

// InitUpload / UploadSession / UploadStatus / UploadManager 切片上传门面类型。
type (
	InitUpload    = core.InitUpload
	UploadSession = core.UploadSession
	UploadStatus  = core.UploadStatus
	UploadManager = core.UploadManager
)

// NewUploadManager 创建基于 FileSystem 的切片上传管理器。
func NewUploadManager(fs core.FileSystem) (UploadManager, error) {
	return fupload.NewManager(fs)
}

// ImageOptions 图片处理配置。
type ImageOptions = imagex.Options

// ImageCodec 可选图片编解码器（WebP/AVIF 等）。
type ImageCodec = imagex.Codec

// RegisterImageCodec 注册图片编解码器。
func RegisterImageCodec(format string, codec ImageCodec) {
	imagex.RegisterCodec(format, codec)
}

// ResizeImage 缩放图片并写入 FileSystem。
func ResizeImage(fs core.FileSystem, src, dst string, width, height int, opts ImageOptions) (*core.FileInfo, error) {
	return imagex.ResizeFile(fs, src, dst, width, height, opts)
}

// ThumbnailImage 生成缩略图并写入 FileSystem。
func ThumbnailImage(fs core.FileSystem, src, dst string, maxWidth, maxHeight int, opts ImageOptions) (*core.FileInfo, error) {
	return imagex.ThumbnailFile(fs, src, dst, maxWidth, maxHeight, opts)
}

// ---------- 组件工厂转发
// NewRequest 选择并实例化请求组件
func NewRequest(name string, r *http.Request, w http.ResponseWriter) (api.Request, error) {
	return api.NewRequest(name, r, w)
}

// NewResponse 选择并实例化响应组件
func NewResponse(name string, request api.Request, config map[string]any) (api.Response, error) {
	return api.NewResponse(name, request, config)
}

// NewRouter 选择并实例化路由组件
func NewRouter(name string, request api.Request) (api.Router, error) {
	return api.NewRouter(name, request)
}

// NewCache 选择并实例化缓存组件
func NewCache(name string, config map[string]any) (core.Cache, error) {
	return core.NewCache(name, config)
}

// NewCookie 选择并实例化 Cookie 组件
func NewCookie(name string, config map[string]any) (core.Cookie, error) {
	return core.NewCookie(name, config)
}

// NewDb 选择并实例化数据库组件
func NewDb(name string, config map[string]any) (core.Db, error) {
	return core.NewDb(name, config)
}

// NewLang 选择并实例化多语言组件
func NewLang(name string, config map[string]any) (core.Lang, error) {
	return core.NewLang(name, config)
}

// NewLogger 选择并实例化日志组件
func NewLogger(name string, ctx context.Context, config map[string]any) (core.Logger, error) {
	return core.NewLogger(name, ctx, config)
}

// ---------- 路由表(进程级)
// RouteTable 进程级路由表, 启动时构建一次, 之后只读
type RouteTable = router.RouteTable

// NewRouteTable 创建进程级路由表
func NewRouteTable() *RouteTable {
	return router.NewRouteTable()
}

// NewRouterWithTable 绑定路由表创建每请求路由器(不重建树)
func NewRouterWithTable(table *RouteTable, request api.Request) (api.Router, error) {
	return router.NewRouterWithTable(table, request), nil
}

// ---------- 会话与验证
// NewSession 选择并实例化会话驱动(memory)
func NewSession(name string, req api.Request, config map[string]any) (core.Session, error) {
	return api.NewSession(name, req, config)
}

// FieldErrors 字段校验错误
type FieldErrors = core.FieldErrors

// NewValidate 选择并实例化验证器(default)
func NewValidate(name string, config map[string]any) (core.Validate, error) {
	return core.NewValidate(name, config)
}

// ---------- 通知与日志钩子// NewNotifier 选择并实例化通知渠道(email/webhook)
func NewNotifier(name string, config map[string]any) (core.Notifier, error) {
	return core.NewNotifier(name, config)
}

// AlertOptions 告警钩子配置
type AlertOptions = notifierAlert.Options

// NewAlertHook 创建"日志→通知"适配器, 通过 Logger.AddHook 挂载
func NewAlertHook(notifier core.Notifier, opts AlertOptions) core.LogHook {
	return notifierAlert.New(notifier, opts)
}

// QueueOptions 通知队列配置
type QueueOptions = notifierQueue.Options

// QueueStats 通知队列统计
type QueueStats = notifierQueue.Stats

// NewNotifierQueue 给任意通知渠道增加异步队列(重试/背压)
// 使用方需在退出时调用 Close 排空队列
func NewNotifierQueue(inner core.Notifier, opts QueueOptions) *notifierQueue.Queue {
	return notifierQueue.New(inner, opts)
}

// StreamQueueOptions Redis Streams 持久队列配置
type StreamQueueOptions = notifierQueue.StreamOptions

// NewStreamQueue 创建 Redis Streams 持久通知队列(单机)
func NewStreamQueue(inner core.Notifier, addr, password string, db int, opts StreamQueueOptions) (*notifierQueue.StreamQueue, error) {
	client := redisx.New(redisx.Config{Addr: addr, Password: password, DB: db})
	return notifierQueue.NewStream(inner, client, opts)
}

// NewStreamQueueCluster 创建 Redis Streams 持久通知队列(集群)
func NewStreamQueueCluster(inner core.Notifier, addrs []string, password string, opts StreamQueueOptions) (*notifierQueue.StreamQueue, error) {
	client := redisx.NewCluster(redisx.ClusterConfig{Addrs: addrs, Password: password})
	return notifierQueue.NewStream(inner, client, opts)
}

// ---------- 可观测性适配
// MetricsRegistry Prometheus 指标注册表(实现 core.Metrics)
type MetricsRegistry = obsPrometheus.Registry

// NewMetricsRegistry 创建指标注册表
func NewMetricsRegistry() *MetricsRegistry {
	return obsPrometheus.New()
}

// OTelSpan 最小 Span 接口(用官方 SDK 实现)
type OTelSpan = obsOtel.Span

// OTelStarter 最小 TracerProvider 接口
type OTelStarter = obsOtel.Starter

// NewOTelTracer 把 OTel 桥接为 core.Tracer
func NewOTelTracer(starter OTelStarter) core.Tracer {
	return obsOtel.New(starter)
}

// TraceContext W3C trace 上下文
type TraceContext = obsOtel.TraceContext

// NewTraceContext 生成新的 trace 上下文
func NewTraceContext() TraceContext { return obsOtel.NewTraceContext() }

// ParseTraceParent 解析 traceparent
func ParseTraceParent(value string) (TraceContext, bool) {
	return obsOtel.ParseTraceParent(value)
}

// InjectTraceParent 注入 traceparent
func InjectTraceParent(ctx context.Context, header http.Header) {
	obsOtel.Inject(ctx, header)
}

// ExtractTraceParent 提取 traceparent
func ExtractTraceParent(ctx context.Context, header http.Header) context.Context {
	return obsOtel.Extract(ctx, header)
}

// ---------- 数据库便捷构造
// NewMysqlWithConf 使用结构体配置构造 MySQL 驱动
func NewMysqlWithConf(opts *MysqlOpts) (core.Db, error) {
	return db.NewMysqlWithConf(opts)
}

// ---------- 导出使用方必需的内部类型
// 说明: 这些类型出现在 core 接口的入参/配置中, 不导出则外部无法使用
type (
	// Expire 表达式条件, 支持 eq/ne/lt/lte/gt/gte/in/like/left_like/right_like
	Expire[T cmp.Ordered] = condition.Expire[T]
	// Range 范围条件, 左闭右开
	Range[T cmp.Ordered] = condition.Range[T]
	// RangeTime 时间范围条件, 左闭右开
	RangeTime = condition.RangeTime
	// ExpireTime 时间表达式条件
	ExpireTime = condition.ExpireTime
	// MysqlOpts MySQL 驱动配置
	MysqlOpts = db.MysqlOpts
)

// ---------- 条件构造器
// NewExpire 创建表达式条件
func NewExpire[T cmp.Ordered](column string) *Expire[T] {
	return condition.NewExpire[T](column)
}

// NewRange 创建范围条件
func NewRange[T cmp.Ordered](column string) *Range[T] {
	return condition.NewRange[T](column)
}

// NewRangeTime 创建时间范围条件
func NewRangeTime(column string) *RangeTime {
	return condition.NewRangeTime(column)
}

// NewExpireTime 创建时间表达式条件
func NewExpireTime(column string) *ExpireTime {
	return condition.NewExpireTime(column)
}

// ---------- 日志等级常量
const (
	// LevelTrace 追踪级别, 低于 Debug
	LevelTrace = logger.LevelTrace
	// LevelNotice 通知级别, 介于 Info 与 Warn 之间
	LevelNotice = logger.LevelNotice
	// LevelFatal 致命级别, 仅记录不退出
	LevelFatal = logger.LevelFatal
	// LevelEmergency 紧急级别, 仅记录不退出
	LevelEmergency = logger.LevelEmergency
)

// 编译期断言: 等级常量必须是 slog.Level
var (
	_ slog.Level = LevelTrace
	_ slog.Level = LevelNotice
	_ slog.Level = LevelFatal
	_ slog.Level = LevelEmergency
)
