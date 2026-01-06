# Build Instructions with Copyright Protection

## Building with Copyright Watermark

To build the application with embedded copyright information:

```bash
go build -ldflags "\
  -X main.buildCopyright='Copyright (c) 2024 Fluxor Framework. All Rights Reserved.' \
  -X main.buildLicense='Proprietary - Unauthorized copying, modification, or distribution is prohibited.' \
  -X main.buildVersion='1.0.0' \
  -X main.buildTime='$(date -u +%Y-%m-%dT%H:%M:%SZ)' \
  -s -w" \
  -o url-shortener \
  .
```

## Build Script

Create a `build.sh` script:

```bash
#!/bin/bash
VERSION=${1:-"1.0.0"}
BUILD_TIME=$(date -u +%Y-%m-%dT%H:%M:%SZ)

go build -ldflags "\
  -X main.buildCopyright='Copyright (c) 2024 Fluxor Framework. All Rights Reserved.' \
  -X main.buildLicense='Proprietary - Unauthorized copying, modification, or distribution is prohibited.' \
  -X main.buildVersion='${VERSION}' \
  -X main.buildTime='${BUILD_TIME}' \
  -s -w" \
  -o url-shortener \
  .

echo "Build complete: url-shortener"
echo "Copyright information embedded in binary"
```

## Copyright Protection Features

1. **Source Code Headers**: All Go files contain copyright headers
2. **Build-Time Watermark**: Copyright info embedded in binary via ldflags
3. **Runtime Display**: Copyright notice shown on application startup
4. **License Notice**: Proprietary license terms included

## Notes

- The `-s -w` flags strip debug symbols and reduce binary size
- Copyright information is embedded at build time and cannot be removed
- The watermark is displayed every time the application starts
- Source code headers prevent unauthorized copying

