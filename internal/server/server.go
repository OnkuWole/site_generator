package server

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gorilla/websocket"
	"github.com/user/ssg/internal/builder"
	"github.com/user/ssg/internal/config"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// Server is the development server with live reload
type Server struct {
	config     *config.Config
	port       int
	reloadChan chan bool
	clients    map[*websocket.Conn]bool
}

// NewServer creates a new development server
func NewServer(cfg *config.Config, port int) *Server {
	return &Server{
		config:     cfg,
		port:       port,
		reloadChan: make(chan bool, 10),
		clients:    make(map[*websocket.Conn]bool),
	}
}

// Start starts the development server
func (s *Server) Start() error {
	// Initial build
	fmt.Println("Building site...")
	b := builder.NewBuilder(s.config)
	if err := b.Build(); err != nil {
		return fmt.Errorf("initial build failed: %w", err)
	}
	fmt.Println("✓ Build complete")

	// Start file watcher
	watcher, err := NewWatcher(s.config, s.reloadChan)
	if err != nil {
		return fmt.Errorf("failed to create watcher: %w", err)
	}
	defer watcher.Close()

	if err := watcher.Start(); err != nil {
		return fmt.Errorf("failed to start watcher: %w", err)
	}

	// Start reload broadcaster
	go s.broadcastReloads()

	// Setup HTTP handlers
	http.HandleFunc("/livereload", s.handleWebSocket)
	http.HandleFunc("/", s.handleRequest)

	addr := fmt.Sprintf(":%d", s.port)
	fmt.Printf("\n🚀 Server running at http://localhost%s\n", addr)
	fmt.Println("Watching for changes...")

	return http.ListenAndServe(addr, nil)
}

// handleRequest handles HTTP requests for static files
func (s *Server) handleRequest(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if path == "/" {
		path = "/index.html"
	}

	// Construct file path
	filePath := filepath.Join(s.config.OutputDir, path)

	// Check if file exists
	info, err := os.Stat(filePath)
	if err != nil || info.IsDir() {
		// Try adding .html extension
		filePath = filepath.Join(s.config.OutputDir, path+".html")
		if _, err := os.Stat(filePath); err != nil {
			http.NotFound(w, r)
			return
		}
	}

	// Read file
	content, err := os.ReadFile(filePath)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// Inject live reload script for HTML files
	if strings.HasSuffix(filePath, ".html") {
		content = s.injectLiveReload(content)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
	} else {
		// Set appropriate content type
		ext := filepath.Ext(filePath)
		contentType := getContentType(ext)
		w.Header().Set("Content-Type", contentType)
	}

	w.Write(content)
}

// injectLiveReload injects the live reload script into HTML
func (s *Server) injectLiveReload(content []byte) []byte {
	script := fmt.Sprintf(`
<script>
(function() {
    var ws = new WebSocket('ws://localhost:%d/livereload');
    ws.onmessage = function(event) {
        if (event.data === 'reload') {
            console.log('Reloading page...');
            location.reload();
        }
    };
    ws.onerror = function() {
        console.log('Live reload disconnected');
    };
})();
</script>
</body>`, s.port)

	html := string(content)
	html = strings.Replace(html, "</body>", script, 1)
	return []byte(html)
}

// handleWebSocket handles WebSocket connections for live reload
func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	defer conn.Close()

	s.clients[conn] = true
	defer delete(s.clients, conn)

	// Keep connection alive
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			break
		}
	}
}

// broadcastReloads broadcasts reload messages to all connected clients
func (s *Server) broadcastReloads() {
	for range s.reloadChan {
		for client := range s.clients {
			if err := client.WriteMessage(websocket.TextMessage, []byte("reload")); err != nil {
				log.Printf("Failed to send reload message: %v", err)
				client.Close()
				delete(s.clients, client)
			}
		}
	}
}

// getContentType returns the content type for a file extension
func getContentType(ext string) string {
	types := map[string]string{
		".css":  "text/css",
		".js":   "application/javascript",
		".json": "application/json",
		".png":  "image/png",
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".gif":  "image/gif",
		".svg":  "image/svg+xml",
		".ico":  "image/x-icon",
		".woff": "font/woff",
		".woff2": "font/woff2",
		".ttf":  "font/ttf",
		".eot":  "application/vnd.ms-fontobject",
	}

	if ct, ok := types[ext]; ok {
		return ct
	}
	return "application/octet-stream"
}

