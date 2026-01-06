# Set port (mặc định là 8080)
export PORT=8080

# Set database path (mặc định là urlshortener.db)
export DB_PATH=urlshortener.db

# build
cd examples/url-shortener && ./build.sh

# back to root
cd ../..

# Chạy app
./examples/url-shortener/url-shortener