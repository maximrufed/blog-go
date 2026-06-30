package transport

import (
	"context"
	"embed"
	"io/fs"
	"log"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	blogv1 "github.com/maximrufed/blog-go/api/blog/v1"
	"github.com/maximrufed/blog-go/internal/config"
)

//go:embed blog.swagger.json
var swaggerData []byte

//go:embed swagger-ui
var swaggerFiles embed.FS

func RunRestServer(svc blogv1.BlogServiceServer, cfg *config.Config) {
	gwMux := runtime.NewServeMux()

	if err := blogv1.RegisterBlogServiceHandlerServer(
		context.Background(),
		gwMux,
		svc,
	); err != nil {
		log.Fatalf("register gateway failed %v", err)
	}

	mux := http.NewServeMux()

	swaggerUI, err := fs.Sub(swaggerFiles, "swagger-ui")
	if err != nil {
		log.Fatalf("swagger-ui fs: %v", err)
	}
	swaggerStatic := http.StripPrefix("/swagger-ui/", http.FileServer(http.FS(swaggerUI)))

	// swagger.json
	mux.HandleFunc("/swagger-ui/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(swaggerData)
	})

	mux.HandleFunc("/swagger-ui", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/swagger-ui/", http.StatusPermanentRedirect)
	})

	mux.Handle("/swagger-ui/", swaggerStatic)

	// grcp-gateway
	mux.Handle("/", gwMux)

	server := &http.Server{
		Addr:    cfg.HTTPAddr,
		Handler: mux,
	}

	log.Printf("http server listening on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("http server fail %v", err)
	}

}
