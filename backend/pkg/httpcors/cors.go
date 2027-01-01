// Package httpcors 为 kratos REST 服务补挂 CORS 过滤器。
//
// 背景：kratos v2.9 的 http.Filter 选项是“覆盖”而非“追加”语义
// （server.go: func Filter(...) { o.filters = filters }）。kratos-bootstrap
// 先追加 CORS，再在 pprof 关闭（默认）时追加 /debug 拦截过滤器，后者会把
// CORS 覆盖掉，导致浏览器跨域预检 404/无 Access-Control-Allow-Origin。
// 因此这里在 bootstrap 构建完成后、请求体护栏之前，按同一份配置再包一层。
package httpcors

import (
	nethttp "net/http"

	"github.com/gorilla/handlers"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
)

// Wrap 按 server.rest.cors 配置包装 handler；未配置 CORS 时原样返回。
func Wrap(cfg *conf.Bootstrap, next nethttp.Handler) nethttp.Handler {
	rest := cfg.GetServer().GetRest()
	cors := rest.GetCors()
	if cors == nil {
		return next
	}

	opts := []handlers.CORSOption{
		handlers.AllowedHeaders(cors.GetHeaders()),
		handlers.AllowedMethods(cors.GetMethods()),
		handlers.AllowedOrigins(cors.GetOrigins()),
	}
	if cors.GetAllowCredentials() {
		opts = append(opts, handlers.AllowCredentials())
	}

	return handlers.CORS(opts...)(next)
}
