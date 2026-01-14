# SSR App - Build & Release Guide

Hướng dẫn chi tiết để build và phát hành binary SSR App cho cộng đồng.

## Quick Start

### Build Binary (Local)

```bash
# Cách 1: Sử dụng Makefile (Khuyến nghị)
make ssr-build-linux        # Build cho Linux
make ssr-build-darwin       # Build cho macOS
make ssr-build-windows      # Build cho Windows
make ssr-build-all          # Build cho tất cả platform

# Cách 2: Sử dụng build script
cd cmd/ssr-example
./build.sh linux            # Build cho Linux
./build.sh all              # Build cho tất cả platform

# Cách 3: Build thủ công
cd cmd/ssr-example
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o ssr-app-linux-amd64 main.go
```

### Binary Output

Sau khi build, các binary sẽ nằm trong thư mục `cmd/ssr-example/dist/`:

```
dist/
├── ssr-app-linux-amd64              # Linux 64-bit
├── ssr-app-linux-amd64.sha256       # Checksum
├── ssr-app-darwin-arm64             # macOS Apple Silicon
├── ssr-app-darwin-arm64.sha256
├── ssr-app-darwin-amd64             # macOS Intel
├── ssr-app-darwin-amd64.sha256
├── ssr-app-windows-amd64.exe        # Windows 64-bit
└── ssr-app-windows-amd64.exe.sha256
```

### Sử dụng Binary

```bash
# 1. Cấp quyền thực thi (Linux/macOS)
chmod +x ssr-app-linux-amd64

# 2. Cấu hình WordPress URL
export WORDPRESS_URL="https://gitvn.com"

# 3. Chạy ứng dụng
./ssr-app-linux-amd64
```

**Lưu ý:** Node.js SSR server phải chạy riêng trên port `3001`. Xem README.md để biết cách setup.

## GitHub Releases (Tự động)

### Tạo Release Tự động

Khi push tag bắt đầu bằng `ssr-app-v`, GitHub Actions sẽ tự động:
1. Build binary cho tất cả platform
2. Tạo checksum để verify
3. Tạo GitHub Release với tất cả binary đính kèm

#### Cách 1: Tạo tag và push

```bash
# Tạo tag
git tag ssr-app-v1.0.0
git push origin ssr-app-v1.0.0
```

#### Cách 2: Manual trigger qua GitHub UI

1. Vào **Actions** → **SSR App Release**
2. Click **Run workflow**
3. Nhập version (ví dụ: `v1.0.0`)
4. Check **Publish to GitHub Releases**
5. Click **Run workflow**

### Release Assets

Mỗi release sẽ bao gồm:
- ✅ Binary cho tất cả platform (Linux AMD64/ARM64, macOS AMD64/ARM64, Windows AMD64)
- ✅ SHA256 checksums để verify
- ✅ File `checksums.txt` tổng hợp

### Verify Binary sau khi Download

```bash
# Linux/macOS
sha256sum -c checksums.txt

# Hoặc verify file riêng lẻ
sha256sum ssr-app-linux-amd64
cat ssr-app-linux-amd64.sha256

# Windows
certutil -hashfile ssr-app-windows-amd64.exe SHA256
# So sánh với checksum trong file .sha256
```

## Docker Build

### Build Docker Image

```bash
# Build từ project root
docker build -f cmd/ssr-example/Dockerfile -t fluxor-ssr:latest .
```

### Run Docker Container

```bash
docker run -d \
  -p 8080:8080 \
  -e WORDPRESS_URL="https://gitvn.com" \
  --name ssr-app \
  fluxor-ssr:latest
```

### Docker Compose

Sử dụng `docker-compose.yml` ở project root để chạy toàn bộ stack:
- SSR App (Go binary)
- WordPress instance
- MySQL database

## Distribution Package (Cho cộng đồng)

Tạo package để phát hành cho cộng đồng:

```bash
# Tạo thư mục distribution
mkdir -p ssr-app-dist
cd ssr-app-dist

# Copy binary
cp ../cmd/ssr-example/dist/ssr-app-linux-amd64 ./ssr-app

# Tạo file .env.example
cat > .env.example << EOF
WORDPRESS_URL=https://gitvn.com
PORT=8080
EOF

# Tạo README hướng dẫn
cat > README.md << 'EOF'
# SSR App

## Quick Start

1. Cấp quyền thực thi:
   ```bash
   chmod +x ssr-app
   ```

2. Cấu hình WordPress URL:
   ```bash
   export WORDPRESS_URL="https://your-wordpress-site.com"
   ```

3. Chạy ứng dụng:
   ```bash
   ./ssr-app
   ```

4. Mở trình duyệt: http://localhost:8080

## Yêu cầu

- Linux/macOS/Windows (64-bit)
- Node.js SSR server chạy trên port 3001 (xem README.md gốc)

## Cấu hình

- `WORDPRESS_URL`: Địa chỉ WordPress site (mặc định: https://gitvn.com)
- Port mặc định: 8080
EOF

# Package
tar -czf ssr-app-linux-amd64.tar.gz ssr-app .env.example README.md

# Hoặc tạo ZIP cho Windows
zip -r ssr-app-windows-amd64.zip ssr-app-windows-amd64.exe .env.example README.md
```

## Build Options

### Makefile Targets

```bash
make ssr-build              # Build cho platform hiện tại
make ssr-build-linux        # Build cho Linux AMD64
make ssr-build-darwin       # Build cho macOS ARM64
make ssr-build-darwin-amd64 # Build cho macOS Intel
make ssr-build-windows      # Build cho Windows AMD64
make ssr-build-all          # Build cho tất cả platform
make ssr-clean              # Xóa build artifacts
```

### Build Script Options

```bash
./build.sh                  # Build cho platform hiện tại
./build.sh linux            # Build cho Linux AMD64
./build.sh linux-arm64      # Build cho Linux ARM64
./build.sh darwin           # Build cho macOS (auto-detect arch)
./build.sh windows          # Build cho Windows AMD64
./build.sh all              # Build cho tất cả platform
./build.sh linux v1.0.0     # Build với version cụ thể
```

### Manual Build Commands

```bash
# Linux AMD64
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -ldflags="-s -w" -o ssr-app-linux-amd64 main.go

# Linux ARM64
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 \
  go build -ldflags="-s -w" -o ssr-app-linux-arm64 main.go

# macOS ARM64 (Apple Silicon)
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 \
  go build -ldflags="-s -w" -o ssr-app-darwin-arm64 main.go

# macOS AMD64 (Intel)
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 \
  go build -ldflags="-s -w" -o ssr-app-darwin-amd64 main.go

# Windows AMD64
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 \
  go build -ldflags="-s -w" -o ssr-app-windows-amd64.exe main.go
```

## Build Flags Explained

- `CGO_ENABLED=0`: Tắt CGO để tạo static binary (không phụ thuộc thư viện hệ thống)
- `-ldflags="-s -w"`: 
  - `-s`: Strip symbol table (giảm kích thước)
  - `-w`: Strip DWARF debug info (giảm kích thước thêm)
- `GOOS`/`GOARCH`: Target operating system và architecture

## Binary Size

Kích thước binary sau khi tối ưu:
- Linux AMD64: ~15-20 MB
- macOS ARM64: ~15-20 MB  
- Windows AMD64: ~15-20 MB

## Troubleshooting

### Build fails với "cannot find package"

Đảm bảo bạn đang chạy từ project root hoặc có `go.mod` đúng:

```bash
# Kiểm tra go.mod
cat go.mod | head -1
# Should show: module github.com/fluxorio/fluxor
```

### Binary quá lớn

Đảm bảo đã dùng flags `-s -w`:

```bash
go build -ldflags="-s -w" -o ssr-app main.go
```

### Binary không chạy được trên Linux khác

Đảm bảo build với `CGO_ENABLED=0` để tạo static binary:

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ...
```

## CI/CD Integration

GitHub Actions workflow (`.github/workflows/ssr-app-release.yml`) sẽ tự động:
- ✅ Detect tag pattern `ssr-app-v*`
- ✅ Build cho tất cả platform
- ✅ Generate checksums
- ✅ Create GitHub Release
- ✅ Attach all binaries

Workflow có thể trigger:
- Push tag (tự động)
- Manual dispatch (workflow_dispatch)

## Best Practices

1. **Luôn generate checksums** để người dùng verify binary
2. **Test binary trên platform target** trước khi release
3. **Sử dụng semantic versioning** cho tags (v1.0.0, v1.1.0, etc.)
4. **Tạo release notes** mô tả thay đổi
5. **Package kèm README** với hướng dẫn sử dụng

## Next Steps

- [ ] Test binary trên các platform khác nhau
- [ ] Setup automated testing trong CI
- [ ] Tạo Docker image và push lên registry
- [ ] Thiết lập update mechanism (nếu cần)
