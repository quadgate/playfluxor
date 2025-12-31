# File-based Routing with Smarty-style Templates

## Overview
Implement file-based routing và template engine giống Smarty cho hellowork1 service:
- Tự động scan HTML files trong `templates/` folder
- Tự động tạo routes dựa trên file names
- Template engine với Smarty-style syntax `{$variable}`

## Questions cần làm rõ

1. **Template syntax:**
   - a) Smarty-style: `{$variable}`, `{if $condition}...{/if}`
   - b) Go template: `{{.variable}}`, `{{if .condition}}...{{end}}`
   - c) Custom: Mô tả syntax bạn muốn

2. **Folder structure:**
   - a) `templates/` folder trong hellowork1/
   - b) `html/` folder
   - c) Khác

3. **Route mapping:**
   - a) `templates/index.html` → `/index` (bỏ .html)
   - b) `templates/index.html` → `/index.html` (giữ .html)
   - c) Nested: `templates/about/team.html` → `/about/team`

4. **Template variables:**
   - a) Predefined: service, timestamp, port (giống hiện tại)
   - b) Custom: Pass data từ handler
   - c) Cả hai

## Implementation Plan (sau khi có answers)

### 1. Create template engine
- Parse Smarty-style syntax `{$var}` hoặc Go template
- Support variables, conditionals, loops

### 2. File-based routing
- Scan `templates/` folder khi Start()
- Auto-register routes cho mỗi `.html` file
- Support nested folders

### 3. Template rendering
- Load template file
- Render với data (service info, timestamp, etc.)
- Return HTML response

## Files to Create/Modify
- `examples/fluxor-project/hellowork1/templates/` - Template files
- `examples/fluxor-project/hellowork1/main.go` - Add file-based routing logic
- Template engine helper functions

