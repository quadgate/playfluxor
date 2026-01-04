#!/bin/bash

# Script to convert markdown to PDF with Mermaid.js support
# Usage: ./export-markdown-to-pdf.sh <input.md> [output.pdf]

INPUT_FILE="${1:-docs/ecommerce-system-architecture.md}"
OUTPUT_FILE="${2:-docs/ecommerce-system-architecture.pdf}"
# Remove .pdf or .html extension if present, then add .html
BASE_NAME="${OUTPUT_FILE%.pdf}"
BASE_NAME="${BASE_NAME%.html}"
HTML_FILE="${BASE_NAME}.html"
TEMP_HTML="${HTML_FILE}.tmp"

if [ ! -f "$INPUT_FILE" ]; then
    echo "Error: File not found: $INPUT_FILE"
    exit 1
fi

echo "Converting $INPUT_FILE to PDF..."

# Step 1: Convert markdown to HTML using pandoc
echo "Step 1: Converting markdown to HTML..."
pandoc "$INPUT_FILE" \
    --from markdown \
    --to html5 \
    --standalone \
    --css=https://cdn.jsdelivr.net/npm/github-markdown-css@5/github-markdown.min.css \
    --output "$TEMP_HTML"

if [ ! -f "$TEMP_HTML" ]; then
    echo "Error: Failed to generate HTML file"
    exit 1
fi

# Step 2: Inject Mermaid.js and initialization script
echo "Step 2: Adding Mermaid.js support..."

# Mermaid.js CDN link
MERMAID_SCRIPT='<script src="https://cdn.jsdelivr.net/npm/mermaid@10/dist/mermaid.min.js"></script>'

# Mermaid initialization script
INIT_SCRIPT='<script>
  document.addEventListener("DOMContentLoaded", function() {
    mermaid.initialize({ 
      startOnLoad: true,
      theme: "default",
      securityLevel: "loose",
      flowchart: {
        useMaxWidth: true,
        htmlLabels: true
      }
    });
    
    // Wait for Mermaid to render, then adjust for print
    setTimeout(function() {
      const diagrams = document.querySelectorAll(".mermaid");
      diagrams.forEach(function(diagram) {
        const svg = diagram.querySelector("svg");
        if (svg) {
          svg.style.maxWidth = "100%";
          svg.style.height = "auto";
        }
      });
    }, 1000);
  });
</script>'

# Try Python first (most reliable for string replacement)
if command -v python3 &> /dev/null; then
    python3 << PYTHON_SCRIPT
import sys
import re

html_file = "$TEMP_HTML"
output_file = "$HTML_FILE"

with open(html_file, 'r', encoding='utf-8') as f:
    html = f.read()

# Fix Mermaid code blocks: convert <pre class="mermaid"><code> to <div class="mermaid">
# This ensures better compatibility with Mermaid.js
html = re.sub(r'<pre class="mermaid"><code>', '<div class="mermaid">', html)
html = re.sub(r'</code></pre>', '</div>', html, count=html.count('</code></pre>'))

# Inject Mermaid.js before </head>
mermaid_script = """$MERMAID_SCRIPT"""
init_script = """$INIT_SCRIPT"""

# Replace </head> with Mermaid script + </head>
if '</head>' in html:
    html = html.replace('</head>', mermaid_script + '\n</head>')
else:
    # If no </head>, add before </body>
    html = html.replace('</body>', mermaid_script + '\n</body>')

# Replace </body> with init script + </body>
if '</body>' in html:
    html = html.replace('</body>', init_script + '\n</body>')
else:
    html = html + init_script

with open(output_file, 'w', encoding='utf-8') as f:
    f.write(html)
PYTHON_SCRIPT
    rm -f "$TEMP_HTML"
elif command -v node &> /dev/null; then
    # Fallback to Node.js
    node << NODE_SCRIPT
const fs = require('fs');
const html = fs.readFileSync('$TEMP_HTML', 'utf8');
const mermaidScript = '$MERMAID_SCRIPT';
const initScript = \`$INIT_SCRIPT\`;

let result = html;
// Fix Mermaid code blocks: convert <pre class="mermaid"><code> to <div class="mermaid">
result = result.replace(/<pre class="mermaid"><code>/g, '<div class="mermaid">');
result = result.replace(/<\/code><\/pre>/g, '</div>');

if (result.includes('</head>')) {
  result = result.replace('</head>', mermaidScript + '\\n</head>');
} else {
  result = result.replace('</body>', mermaidScript + '\\n</body>');
}

if (result.includes('</body>')) {
  result = result.replace('</body>', initScript + '\\n</body>');
} else {
  result = result + initScript;
}

fs.writeFileSync('$HTML_FILE', result, 'utf8');
NODE_SCRIPT
    rm -f "$TEMP_HTML"
else
    # Final fallback: Use awk (more reliable for multi-line)
    echo "⚠️  Python/Node.js not found. Using awk fallback..."
    # Note: awk fallback doesn't fix Mermaid code blocks, but Mermaid.js should handle it
    awk -v mermaid="$MERMAID_SCRIPT" -v init="$INIT_SCRIPT" '
    /<\/head>/ {
        print mermaid
        print
        next
    }
    /<\/body>/ {
        print init
        print
        next
    }
    { print }
    ' "$TEMP_HTML" > "$HTML_FILE"
    rm -f "$TEMP_HTML"
    echo "⚠️  Note: For best Mermaid rendering, Python or Node.js is recommended."
fi

echo "✅ HTML file created with Mermaid.js support: $HTML_FILE"

# Step 3: Convert to PDF if wkhtmltopdf is available
if command -v wkhtmltopdf &> /dev/null; then
    echo "Step 3: Converting HTML to PDF with wkhtmltopdf..."
    echo "⚠️  Note: wkhtmltopdf may not render Mermaid diagrams perfectly."
    echo "   For best results, use browser print method (see instructions below)."
    wkhtmltopdf --enable-local-file-access --enable-javascript --no-stop-slow-scripts "$HTML_FILE" "$OUTPUT_FILE" 2>/dev/null
    if [ -f "$OUTPUT_FILE" ]; then
        echo "✅ PDF created: $OUTPUT_FILE"
        echo ""
        echo "⚠️  Important: Mermaid diagrams may not render correctly in wkhtmltopdf."
        echo "   For best results, use the browser print method:"
        echo "   1. Open $HTML_FILE in your browser"
        echo "   2. Wait for diagrams to render (a few seconds)"
        echo "   3. Press Cmd+P (Mac) or Ctrl+P (Windows/Linux)"
        echo "   4. Select 'Save as PDF' and save"
    else
        echo "⚠️  PDF conversion failed. HTML file is available: $HTML_FILE"
    fi
else
    echo ""
    echo "📄 HTML file ready: $HTML_FILE"
    echo ""
    echo "To create PDF with proper Mermaid diagram rendering:"
    echo "  1. Open $HTML_FILE in your browser"
    echo "  2. Wait a few seconds for Mermaid diagrams to render"
    echo "  3. Press Cmd+P (Mac) or Ctrl+P (Windows/Linux)"
    echo "  4. Select 'Save as PDF' as destination"
    echo "  5. Adjust print settings if needed (margins, scale, etc.)"
    echo "  6. Click 'Save'"
    echo ""
    echo "Alternative: Install wkhtmltopdf (may have limited Mermaid support):"
    echo "  brew install wkhtmltopdf"
fi

