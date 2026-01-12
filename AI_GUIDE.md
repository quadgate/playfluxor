# Hướng dẫn sử dụng Cursor AI với Fluxor Project

## Giới thiệu

Chào mừng bạn đến với **Fluxor Project**! 🚀

Fluxor là một **Enterprise Event-Driven Runtime Engine** cho Go, được thiết kế để xây dựng các hệ thống backend hiệu năng cao với kiến trúc event-driven tương tự Vert.x.

### Về Cursor AI trong Project này

Project này được cấu hình đặc biệt để làm việc với **Cursor AI** - một AI coding assistant mạnh mẽ. Khi bạn mở project trong Cursor, AI sẽ:

- ✅ **Hiểu rõ architecture** của Fluxor (Reactor, EventBus, Verticle patterns)
- ✅ **Suggest code đúng patterns** dựa trên `.cursorrules` file
- ✅ **Giúp bạn navigate codebase** nhanh chóng
- ✅ **Generate code** theo đúng conventions của project
- ✅ **Refactor an toàn** với hiểu biết về toàn bộ codebase

**File `.cursorrules`** trong project chứa tất cả các rules và patterns mà Cursor AI sẽ sử dụng để giúp bạn code đúng chuẩn. Bạn không cần phải nhớ tất cả các patterns - chỉ cần hỏi Cursor AI!

### Lợi ích khi sử dụng Cursor AI

Hướng dẫn này sẽ giúp bạn sử dụng **Cursor AI** hiệu quả khi contribute vào project Fluxor, giúp bạn:
- Hiểu nhanh codebase với sự hỗ trợ của AI
- Viết code đúng patterns và conventions
- Refactor an toàn
- Debug hiệu quả
- Viết tests chất lượng

## Tại sao dùng Cursor với Fluxor?

1. **Hiểu architecture phức tạp**: Fluxor có nhiều patterns (Reactor, EventBus, Verticle) - Cursor giúp bạn hiểu nhanh
2. **Code đúng pattern**: Cursor được cấu hình với `.cursorrules` để suggest code đúng chuẩn
3. **Tìm code liên quan**: Cursor có thể tìm các file/function liên quan nhanh chóng
4. **Refactor an toàn**: Cursor giúp refactor với hiểu biết về toàn bộ codebase
5. **Viết tests**: Cursor có thể generate tests dựa trên code hiện có

## Setup

### 1. Cài đặt Cursor

1. Download Cursor từ [cursor.sh](https://cursor.sh)
2. Cài đặt và mở Cursor
3. Cursor sẽ tự động đọc `.cursorrules` file trong project

### 2. Clone và Setup Project

```bash
# Clone repository
git clone <repository-url>
cd fluxor-homework

# Install dependencies
go mod download

# Verify setup
go build ./...
```

### 3. Cấu hình Cursor

Cursor sẽ tự động đọc `.cursorrules` file. Không cần cấu hình thêm.

**Lưu ý**: Đảm bảo file `.cursorrules` ở root directory của project.

## Workflow với Cursor

### 1. Đọc và hiểu Codebase

#### Sử dụng Chat để hỏi về architecture

**Prompt ví dụ:**
```
"Giải thích cách EventBus hoạt động trong Fluxor"
"Làm thế nào để tạo một Verticle mới?"
"Reactor pattern được implement như thế nào?"
```

#### Sử dụng Codebase Search

- **Cmd/Ctrl + K**: Mở command palette
- **@codebase**: Tìm kiếm trong toàn bộ codebase
- **@files**: Tìm file cụ thể

**Ví dụ:**
```
@codebase How does backpressure work?
@files Find all BaseVerticle implementations
```

### 2. Tìm Code Liên Quan

#### Sử dụng "Go to Definition" và "Find References"

- **F12**: Go to definition
- **Shift + F12**: Find all references
- **Cmd/Ctrl + Click**: Navigate to definition

#### Sử dụng Chat để tìm code

**Prompt ví dụ:**
```
"Tìm tất cả các Verticle sử dụng BaseService"
"Tìm các HTTP endpoint trong pkg/web"
"Tìm các test cases cho EventBus"
```

### 3. Refactor An Toàn

#### Sử dụng Cursor để refactor

1. **Select code** cần refactor
2. **Cmd/Ctrl + K** để mở chat
3. **Prompt**: "Refactor this code to use BaseVerticle pattern"

**Ví dụ:**
```
"Refactor this code to use BaseService instead of manual EventBus handling"
"Extract this logic into a separate component using BaseComponent"
```

#### Kiểm tra sau khi refactor

- Chạy tests: `go test ./...`
- Chạy linter: `golangci-lint run`
- Kiểm tra CI/CD: Push và xem GitHub Actions

### 4. Viết Tests

#### Generate tests với Cursor

**Prompt ví dụ:**
```
"Generate unit tests for this function"
"Create integration tests for this Verticle"
"Write table-driven tests for this handler"
```

#### Best practices khi viết tests

1. **Sử dụng table-driven tests** cho multiple scenarios
2. **Mock interfaces** thay vì concrete types
3. **Test error cases** không chỉ happy path
4. **Test concurrency** cho EventBus và WorkerPool

**Ví dụ prompt:**
```
"Generate table-driven tests for this function with error cases"
"Create tests that verify EventBus message handling"
```

## Tips cho Contributors

### 1. Các Prompts Hữu Ích

#### Hiểu Architecture
```
"Giải thích kiến trúc của Fluxor runtime"
"Làm thế nào Reactor pattern hoạt động?"
"EventBus và WorkerPool khác nhau như thế nào?"
```

#### Tìm Code Patterns
```
"Tìm tất cả các ví dụ sử dụng BaseVerticle"
"Tìm các HTTP server implementations"
"Tìm các workflow node implementations"
```

#### Code Generation
```
"Tạo một Verticle mới sử dụng BaseVerticle pattern"
"Tạo một HTTP endpoint với FastRouter"
"Tạo một service sử dụng BaseService"
```

#### Debug
```
"Tại sao code này có thể bị race condition?"
"Làm thế nào để fix lỗi backpressure này?"
"Tại sao test này fail?"
```

### 2. Sử dụng Cursor để hiểu Architecture

#### Hỏi về Patterns

**Prompt:**
```
"Giải thích Premium Pattern (Base Classes) trong Fluxor"
"Khi nào nên dùng BaseVerticle vs BaseService?"
"Làm thế nào để implement request-reply pattern?"
```

#### Hỏi về Best Practices

**Prompt:**
```
"Best practices khi tạo một Verticle mới"
"Làm thế nào để handle errors đúng cách?"
"Khi nào nên dùng WorkerPool?"
```

### 3. Sử dụng Cursor để viết Code đúng Pattern

#### Generate Code với Pattern

**Prompt:**
```
"Tạo một Verticle mới với BaseVerticle, có consumer cho address 'user.service'"
"Tạo một HTTP server với FastHTTPServer, có endpoint /health và /api/users"
"Tạo một service với BaseService, handle request-reply pattern"
```

#### Refactor để đúng Pattern

**Prompt:**
```
"Refactor code này để sử dụng BaseVerticle thay vì manual implementation"
"Refactor để sử dụng EventBus thay vì direct function calls"
"Refactor để handle blocking work với WorkerPool"
```

### 4. Debug với Cursor

#### Phân tích lỗi

**Prompt:**
```
"Tại sao code này có thể deadlock?"
"Phân tích race condition trong code này"
"Tại sao test này flaky?"
```

#### Fix bugs

**Prompt:**
```
"Fix lỗi backpressure trong code này"
"Fix race condition này"
"Fix memory leak trong code này"
```

## Ví dụ Thực Tế

### 1. Thêm một Endpoint Mới

**Bước 1: Hỏi Cursor về pattern**
```
"Làm thế nào để thêm một HTTP endpoint mới trong Fluxor?"
```

**Bước 2: Xem code hiện có**
```
@codebase Find HTTP endpoint examples in pkg/web
```

**Bước 3: Generate code**
```
"Thêm endpoint GET /api/users/:id vào FastRouter trong MyVerticle"
```

**Bước 4: Viết tests**
```
"Generate tests cho endpoint /api/users/:id"
```

### 2. Thêm một Verticle Mới

**Bước 1: Hỏi về pattern**
```
"Làm thế nào để tạo một Verticle mới với BaseVerticle?"
```

**Bước 2: Generate code**
```
"Tạo một Verticle mới tên UserVerticle, sử dụng BaseVerticle, có consumer cho 'user.events'"
```

**Bước 3: Deploy verticle**
```
"Làm thế nào để deploy verticle này trong main.go?"
```

**Bước 4: Viết tests**
```
"Generate integration tests cho UserVerticle"
```

### 3. Thêm một Workflow Node Mới

**Bước 1: Hiểu workflow engine**
```
"Làm thế nào workflow engine hoạt động trong pkg/workflow?"
```

**Bước 2: Xem examples**
```
@codebase Find workflow node implementations
```

**Bước 3: Implement node**
```
"Tạo một workflow node mới tên 'customFunction' trong pkg/workflow"
```

**Bước 4: Tests**
```
"Generate tests cho customFunction workflow node"
```

### 4. Fix Bug với Cursor

**Bước 1: Phân tích bug**
```
"Phân tích lỗi này: [paste error message]"
```

**Bước 2: Tìm root cause**
```
@codebase Find where this error could occur
```

**Bước 3: Fix**
```
"Fix bug này: [describe bug]"
```

**Bước 4: Verify**
```
"Generate tests để verify fix này"
```

## Best Practices

### 1. Khi nào nên dùng Cursor

✅ **Nên dùng khi:**
- Cần hiểu codebase nhanh
- Generate boilerplate code
- Refactor code
- Viết tests
- Debug complex issues
- Tìm code patterns

❌ **Không nên dùng khi:**
- Viết business logic phức tạp (nên tự code để hiểu rõ)
- Security-critical code (nên review kỹ)
- Performance-critical paths (nên optimize manually)

### 2. Khi nào nên tự code

✅ **Nên tự code khi:**
- Business logic quan trọng
- Algorithm phức tạp
- Performance optimization
- Security-sensitive code

### 3. Code Review Checklist

Trước khi submit PR, kiểm tra:

- [ ] Code follow patterns (BaseVerticle, BaseService, etc.)
- [ ] No blocking on reactor
- [ ] Proper error handling
- [ ] Tests written và passing
- [ ] Linter passes (`golangci-lint run`)
- [ ] CI/CD passes
- [ ] Documentation updated (nếu cần)
- [ ] Performance considered (backpressure, queue sizes)

**Sử dụng Cursor để check:**
```
"Review code này theo Fluxor best practices"
"Check xem code này có vi phạm reactor pattern không?"
"Verify error handling trong code này"
```

## Troubleshooting

### 1. Cursor không hiểu project structure

**Giải pháp:**
- Đảm bảo `.cursorrules` file ở root directory
- Reload Cursor window: `Cmd/Ctrl + Shift + P` → "Reload Window"
- Check xem Cursor có đọc được `.cursorrules` không

### 2. Cursor suggest code sai pattern

**Giải pháp:**
- Reference `.cursorrules` file trong prompt: "Theo .cursorrules, làm thế nào để..."
- Show example code: "Theo pattern này [paste example], tạo code tương tự"
- Be specific: "Sử dụng BaseVerticle pattern, không dùng manual implementation"

### 3. Cursor không tìm được code

**Giải pháp:**
- Sử dụng `@codebase` để search
- Be specific về package: "Tìm trong pkg/core"
- Sử dụng grep/search trong Cursor

### 4. Generated code không đúng

**Giải pháp:**
- Review code carefully trước khi commit
- Run tests và linter
- Ask Cursor to explain: "Giải thích code này làm gì?"
- Iterate: "Fix code này để đúng pattern hơn"

## Advanced Tips

### 1. Sử dụng Multi-file Context

Khi làm việc với nhiều files:
```
"Xem file A và file B, refactor để sử dụng pattern từ file C"
```

### 2. Sử dụng Codebase Search

```
@codebase How is BaseVerticle used in examples?
@files Find all test files for pkg/core
```

### 3. Custom Prompts

Tạo custom prompts cho common tasks:

**Prompt template:**
```
"Tạo một [component type] mới với:
- Name: [name]
- Pattern: [pattern]
- Features: [features]
- Tests: [test requirements]"
```

### 4. Code Review với Cursor

```
"Review PR này theo Fluxor best practices:
- Check reactor pattern compliance
- Verify error handling
- Check performance considerations
- Suggest improvements"
```

## Resources

### Documentation
- `.cursorrules` - Rules cho Cursor AI
- `pkg/core/BASE_CLASSES.md` - Base classes documentation
- `pkg/entrypoint/README.md` - Entrypoint patterns
- `README.md` - Project overview

### Examples
- `cmd/get-started/` - HTTPS server example
- `examples/url-shortener/` - URL shortener service
- `examples/todo-api/` - Todo API example
- `examples/fluxor-project/` - Multi-service example

### CI/CD
- `.github/workflows/` - GitHub Actions workflows
- Check workflows để hiểu testing requirements

## Kết luận

Cursor AI là công cụ mạnh mẽ để contribute vào Fluxor project. Với `.cursorrules` và hướng dẫn này, bạn có thể:

1. ✅ Hiểu codebase nhanh chóng
2. ✅ Viết code đúng patterns
3. ✅ Refactor an toàn
4. ✅ Debug hiệu quả
5. ✅ Viết tests chất lượng

**Nhớ**: Luôn review code generated bởi Cursor, đặc biệt cho business logic và security-critical code.

Happy coding với Cursor! 🚀

