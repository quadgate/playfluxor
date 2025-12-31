# File-based Routing with Go Templates and Properties Config

## Overview
Implement file-based routing với Go template engine và properties file config cho hellowork1 service:
- Tự động scan `html/` folder và tạo routes
- Go template syntax: `{{.variable}}`, `{{if .condition}}...{{end}}`
- Nested paths: `html/about/team.html` → `/about/team`
- Properties file (giống Spring Boot) để config template variables

## Implementation

### 1. Create folder structure
- `examples/fluxor-project/hellowork1/html/` - Template files folder
- `examples/fluxor-project/hellowork1/application.properties` - Config file

### 2. Properties file parser
- Simple parser cho `application.properties` format:
  ```
  service.name=hellowork1
  service.port=8083
  app.title=Hello from Hellowork1
  ```
- Load vào map[string]string khi Start()

### 3. File-based routing
- Scan `html/` folder recursively khi Start()
- Tìm tất cả `.html` files
- Tạo routes tự động:
  - `html/index.html` → `/index`
  - `html/about/team.html` → `/about/team`
  - `html/contact.html` → `/contact`

### 4. Template rendering
- Load template file với `html/template` package
- Merge data:
  - Predefined: service, timestamp, port
  - From properties: tất cả keys trong properties file
- Render và return HTML

### 5. Update main.go
- Add properties file loader
- Add file scanner cho `html/` folder
- Auto-register routes cho mỗi HTML file
- Template renderer function

## Files to Create/Modify

### Create:
- `examples/fluxor-project/hellowork1/html/index.html` - Example template
- `examples/fluxor-project/hellowork1/application.properties` - Config file

### Modify:
- `examples/fluxor-project/hellowork1/main.go` - Add file-based routing logic

## Example Template (index.html)
```html
<!DOCTYPE html>
<html>
<head>
    <title>{{.app.title}}</title>
</head>
<body>
    <h1>Hello from {{.service.name}}!</h1>
    <p>Port: {{.service.port}}</p>
    <p>Timestamp: {{.timestamp}}</p>
    {{if .status}}
    <p>Status: {{.status}}</p>
    {{end}}
</body>
</html>
```

## Example Properties (application.properties)
```
service.name=hellowork1
service.port=8083
app.title=Hello from Hellowork1
status=Running
```

