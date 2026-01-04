# How to View and Export Markdown to PDF

## Quick Methods

### Method 1: Using Pandoc (Recommended)

**Convert to PDF directly:**
```bash
# From project root
cd /Users/khangdc/fluxor-homework
pandoc docs/ecommerce-system-architecture.md -o docs/ecommerce-system-architecture.pdf
```

**Note:** For better PDF formatting, you may need LaTeX:
```bash
brew install --cask basictex
# Then restart terminal and run pandoc command again
```

### Method 2: Using the Export Script

```bash
# From project root
./scripts/export-markdown-to-pdf.sh docs/ecommerce-system-architecture.md
```

### Method 3: HTML Intermediate (No LaTeX Required)

**Step 1: Convert to HTML**
```bash
pandoc docs/ecommerce-system-architecture.md \
    --from markdown \
    --to html5 \
    --standalone \
    --css=https://cdn.jsdelivr.net/npm/github-markdown-css@5/github-markdown.min.css \
    --output docs/ecommerce-system-architecture.html
```

**Step 2: Open in Browser and Print to PDF**
1. Open `docs/ecommerce-system-architecture.html` in your browser
2. Press `Cmd+P` (Mac) or `Ctrl+P` (Windows/Linux)
3. Select "Save as PDF" as destination
4. Click "Save"

### Method 4: Using VS Code / Cursor Extensions

1. **Install Markdown Preview Enhanced extension**
   - Open Extensions (Cmd+Shift+X)
   - Search "Markdown Preview Enhanced"
   - Install it

2. **Preview the document:**
   - Open the markdown file
   - Press `Cmd+Shift+V` (Mac) or `Ctrl+Shift+V` (Windows/Linux)
   - Or right-click → "Markdown Preview Enhanced: Open Preview"

3. **Export to PDF:**
   - In the preview, right-click → "Chrome (Puppeteer) → PDF"
   - Or use command palette: `Cmd+Shift+P` → "Markdown Preview Enhanced: Export (pdf)"

### Method 5: Online Converters

1. **Markdown to PDF:**
   - https://www.markdowntopdf.com/
   - https://dillinger.io/ (has export to PDF)
   - Upload or paste your markdown content

2. **GitHub Gist + Print:**
   - Create a GitHub gist with your markdown
   - View the rendered version
   - Print to PDF from browser

### Method 6: Using Node.js (md-to-pdf)

```bash
# Install globally
npm install -g md-to-pdf

# Convert
md-to-pdf docs/ecommerce-system-architecture.md
```

## Viewing Markdown in Cursor/VS Code

### Built-in Preview

1. **Open the markdown file**
2. **Open preview:**
   - Press `Cmd+Shift+V` (Mac) or `Ctrl+Shift+V` (Windows/Linux)
   - Or click the preview icon in the top-right corner
   - Or right-click → "Open Preview"

3. **Side-by-side view:**
   - Press `Cmd+K V` (Mac) or `Ctrl+K V` (Windows/Linux)
   - This opens preview side-by-side with editor

### Preview Features

- **Live preview**: Updates as you type
- **Mermaid diagrams**: Should render automatically
- **Syntax highlighting**: Code blocks are highlighted
- **Table of contents**: Can be generated with extensions

## Recommended Workflow

For best results with Mermaid diagrams:

1. **Use Markdown Preview Enhanced extension** (Method 4)
   - Best support for Mermaid diagrams
   - Can export directly to PDF
   - Preserves diagram rendering

2. **Or use HTML intermediate method** (Method 3)
   - Pandoc converts markdown to HTML
   - Browser renders Mermaid diagrams (if using Mermaid.js)
   - Print to PDF from browser

## Troubleshooting

### Mermaid Diagrams Not Rendering

If Mermaid diagrams don't show in PDF:

1. **Use HTML intermediate method** and ensure Mermaid.js is included:
```bash
pandoc docs/ecommerce-system-architecture.md \
    --from markdown \
    --to html5 \
    --standalone \
    --embed-resources \
    --variable=mermaid:"https://cdn.jsdelivr.net/npm/mermaid@10/dist/mermaid.min.js" \
    --output docs/ecommerce-system-architecture.html
```

2. **Or use Markdown Preview Enhanced** which has built-in Mermaid support

### PDF Formatting Issues

- Use `--pdf-engine=wkhtmltopdf` with pandoc if available
- Or use browser print method for better control over formatting
- Adjust page margins in browser print settings

