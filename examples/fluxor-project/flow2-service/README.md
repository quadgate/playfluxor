# Hellowork1 Service

Demo service với file-based routing và Go template engine.

## Features

- **File-based Routing**: Tự động tạo routes từ HTML files trong `html/` folder
- **Go Template Engine**: Template syntax `{{.variable}}`, `{{if}}...{{end}}`
- **Properties Config**: Config từ `application.properties` (giống Spring Boot)
- **EventBus Consumers**: Listen events từ `flox.process` và `logs`
- **HTTP Server**: Serve HTML templates trên port `:8083`

## Structure

```
hellowork1/
├── main.go                    # Service entry point
├── config.json               # NATS EventBus config
├── application.properties    # Template variables config
├── html/                     # HTML template files
│   └── index.html           # Template với Go syntax
└── go.mod
```

## Usage

### 1. Start Service

```bash
cd examples/fluxor-project/hellowork1
go run main.go
```

### 2. Access Templates

- `http://localhost:8083/index` - Renders `html/index.html`
- `http://localhost:8083/about/team` - Renders `html/about/team.html` (nested paths)

### 3. Template Variables

Templates có access đến:

**Predefined:**
- `{{.timestamp}}` - Current timestamp with milliseconds
- `{{.service.name}}` - Service name from properties
- `{{.service.port}}` - Service port from properties

**From Properties:**
- `{{.app.title}}` - From `application.properties`
- `{{.status}}` - From `application.properties`
- Any other keys in properties file

**Example Template:**
```html
<h1>{{.app.title}}</h1>
<p>Service: {{.service.name}}</p>
<p>Port: {{.service.port}}</p>
<p>Timestamp: {{.timestamp}}</p>
{{if .status}}
<p>Status: {{.status}}</p>
{{end}}
```

## Configuration

### application.properties

```properties
service.name=hellowork1
service.port=8083
app.title=Hello from Hellowork1
status=Running
```

### config.json

```json
{
  "nats": {
    "url": "nats://127.0.0.1:4222",
    "prefix": "fluxor.demo"
  }
}
```

## File-based Routing

Routes được tạo tự động từ file structure:

- `html/index.html` → `/index`
- `html/about/team.html` → `/about/team`
- `html/contact.html` → `/contact`

Framework tự động:
1. Scan `html/` folder recursively
2. Load và parse Go templates
3. Register routes cho mỗi `.html` file
4. Render templates với data từ properties

## EventBus

Service listen events từ:
- `flox.process` - Process flow events
- `logs` - Log events từ các services khác

## Performance Optimizations

Service includes performance optimizations:
- **ETag Caching**: 304 Not Modified responses for cached content
- **Template Data Caching**: Reduces CPU usage by caching template data
- **Gzip Compression**: 60-70% size reduction for responses >= 1024 bytes
- **Cache-Control Headers**: Browser caching enabled (60 seconds)

See [PERFORMANCE.md](PERFORMANCE.md) for detailed documentation.

## Pattern

Service này demonstrate:
- **State Machine**: Framework quản lý lifecycle
- **File-based Routing**: Auto-routing từ file structure
- **Template Engine**: Go templates với properties
- **Hybrid Service**: HTTP + EventBus trong cùng verticle
- **Performance Optimizations**: ETag, compression, caching

