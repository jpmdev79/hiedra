// Which highlighter language (a key of hlcore's loaders) a file uses.
// Kept apart from hlcore so the UI can call it without loading Shiki.

// Language for a path: by file name, then extension, then a shebang.
const byName: Record<string, string> = {
  dockerfile: 'docker',
  makefile: 'makefile',
  gnumakefile: 'makefile',
  '.bashrc': 'shellscript',
  '.zshrc': 'shellscript',
  '.profile': 'shellscript',
}
const byExt: Record<string, string> = {
  php: 'php', phtml: 'php',
  go: 'go',
  css: 'css', scss: 'scss', less: 'less',
  html: 'html', htm: 'html',
  xml: 'xml', xsd: 'xml', xsl: 'xml', svg: 'xml', csproj: 'xml', plist: 'xml',
  js: 'javascript', mjs: 'javascript', cjs: 'javascript',
  ts: 'typescript', mts: 'typescript', cts: 'typescript',
  jsx: 'jsx', tsx: 'tsx',
  vue: 'vue',
  cs: 'csharp',
  java: 'java',
  py: 'python', pyw: 'python',
  json: 'json', jsonc: 'json',
  yml: 'yaml', yaml: 'yaml',
  sql: 'sql',
  md: 'markdown', markdown: 'markdown',
  sh: 'shellscript', bash: 'shellscript', zsh: 'shellscript',
  mk: 'makefile',
  dockerfile: 'docker',
}

export function langFor(path: string, firstLine = ''): string | null {
  const name = path.slice(path.lastIndexOf('/') + 1).toLowerCase()
  if (byName[name]) return byName[name]
  if (name.startsWith('dockerfile.') || name.endsWith('.dockerfile')) return 'docker'
  const dot = name.lastIndexOf('.')
  if (dot > 0 && byExt[name.slice(dot + 1)]) return byExt[name.slice(dot + 1)]
  const shebang = /^#!.*\b(?:env\s+)?(python3?|node|bash|sh|zsh|php)\b/.exec(firstLine)
  if (shebang) return { python: 'python', python3: 'python', node: 'javascript', php: 'php' }[shebang[1]] ?? 'shellscript'
  return null
}
