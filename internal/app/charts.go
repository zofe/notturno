package app

// Charts: Notturno writes them as Mermaid text and the browser draws them, with Mermaid (MIT) embedded in the binary
// gzipped (web/mermaid-<version>.min.js.gz, its license in web/mermaid-LICENSE.txt). Reports and notes may hold
// ```mermaid blocks too (renderMD).

// mermaidJS: the file under /static/; its version is in the name, since static files are cached for good.
const mermaidJS = "mermaid-13.0.0.min.js"
