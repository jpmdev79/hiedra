// Syntax highlighting with Shiki, kept free of DOM so it can run in a
// worker (highlight.worker.ts) or, as a fallback, on the main thread.
import { createHighlighterCore, type HighlighterCore, type LanguageRegistration, type ThemeRegistration } from 'shiki/core'
import { createJavaScriptRegexEngine } from 'shiki/engine/javascript'

// A run of text with one style: c is a --hl-* colour name (none = plain
// text), f Shiki's font style bits (1 italic, 2 bold, 4 underline).
export interface Tok {
  t: string
  c?: string
  f?: number
}

type Loader = () => Promise<{ default: LanguageRegistration[] }>

// Grammars are loaded on first use; embedded languages (CSS and JS in
// Vue or HTML, SQL in PHP…) come along with their host.
const loaders: Record<string, Loader> = {
  php: () => import('@shikijs/langs/php'),
  go: () => import('@shikijs/langs/go'),
  css: () => import('@shikijs/langs/css'),
  scss: () => import('@shikijs/langs/scss'),
  less: () => import('@shikijs/langs/less'),
  html: () => import('@shikijs/langs/html'),
  xml: () => import('@shikijs/langs/xml'),
  javascript: () => import('@shikijs/langs/javascript'),
  typescript: () => import('@shikijs/langs/typescript'),
  jsx: () => import('@shikijs/langs/jsx'),
  tsx: () => import('@shikijs/langs/tsx'),
  vue: () => import('@shikijs/langs/vue'),
  csharp: () => import('@shikijs/langs/csharp'),
  java: () => import('@shikijs/langs/java'),
  python: () => import('@shikijs/langs/python'),
  json: () => import('@shikijs/langs/json'),
  yaml: () => import('@shikijs/langs/yaml'),
  sql: () => import('@shikijs/langs/sql'),
  markdown: () => import('@shikijs/langs/markdown'),
  shellscript: () => import('@shikijs/langs/shellscript'),
  docker: () => import('@shikijs/langs/docker'),
  makefile: () => import('@shikijs/langs/makefile'),
}

// Colours are CSS variables (style.css defines them for both themes), so
// switching theme needs no re-highlighting.
const v = (name: string) => `var(--hl-${name})`
const theme: ThemeRegistration = {
  name: 'hiedra',
  type: 'dark',
  fg: v('fg'),
  bg: 'transparent',
  settings: [
    { settings: { foreground: v('fg') } },
    { scope: ['comment', 'punctuation.definition.comment', 'string.quoted.docstring'], settings: { foreground: v('comment'), fontStyle: 'italic' } },
    {
      scope: ['keyword', 'storage.type', 'storage.modifier', 'keyword.control', 'variable.language.this', 'variable.language.self', 'constant.language.import-export-all'],
      settings: { foreground: v('keyword') },
    },
    { scope: ['keyword.operator', 'punctuation', 'meta.brace', 'punctuation.definition.tag'], settings: { foreground: v('punct') } },
    { scope: ['keyword.operator.new', 'keyword.operator.expression', 'keyword.operator.logical.python', 'keyword.operator.word'], settings: { foreground: v('keyword') } },
    { scope: ['string', 'markup.inline.raw', 'markup.fenced_code', 'punctuation.definition.string'], settings: { foreground: v('string') } },
    {
      scope: ['constant.numeric', 'constant.language', 'constant.character', 'constant.other', 'support.constant', 'string.regexp', 'variable.other.constant', 'variable.other.enummember'],
      settings: { foreground: v('constant') },
    },
    {
      scope: ['entity.name.function', 'support.function', 'meta.function-call entity.name.function', 'variable.function', 'entity.name.method'],
      settings: { foreground: v('function') },
    },
    {
      scope: ['entity.name.type', 'entity.name.class', 'entity.name.namespace', 'entity.other.inherited-class', 'support.type', 'support.class', 'storage.type.cs', 'storage.type.java', 'storage.type.primitive', 'storage.type.numeric.go', 'storage.type.string.go', 'storage.type.boolean.go', 'storage.type.byte.go', 'storage.type.error.go'],
      settings: { foreground: v('type') },
    },
    { scope: ['entity.name.tag', 'support.class.component'], settings: { foreground: v('tag') } },
    { scope: ['entity.other.attribute-name', 'entity.other.keyframe-offset'], settings: { foreground: v('attr') } },
    {
      scope: ['support.type.property-name', 'meta.object-literal.key', 'entity.name.tag.yaml', 'variable.other.property', 'variable.other.object.property'],
      settings: { foreground: v('property') },
    },
    { scope: ['variable.parameter', 'variable.other.php', 'variable.other.normal.shell', 'punctuation.definition.variable'], settings: { foreground: v('variable') } },
    { scope: ['markup.heading', 'entity.name.section'], settings: { foreground: v('keyword'), fontStyle: 'bold' } },
    { scope: ['markup.bold'], settings: { fontStyle: 'bold' } },
    { scope: ['markup.italic'], settings: { fontStyle: 'italic' } },
    { scope: ['markup.underline.link', 'string.other.link'], settings: { foreground: v('link') } },
  ],
}

// Bigger inputs are left plain: highlighting them would take too long.
const MAX_CHARS = 512 * 1024
const MAX_LINE = 1000

let highlighter: Promise<HighlighterCore> | null = null
const loading = new Map<string, Promise<void>>()

function load(lang: string): Promise<void> {
  let p = loading.get(lang)
  if (!p) {
    highlighter ??= createHighlighterCore({ themes: [theme], langs: [], engine: createJavaScriptRegexEngine({ forgiving: true }) })
    p = Promise.all([highlighter, loaders[lang]()]).then(([h, mod]) => h.loadLanguage(...mod.default))
    loading.set(lang, p)
  }
  return p
}

const prefix = 'var(--hl-'

// Tokenizes each code string separately; null when the language is unknown
// or the input too big. Every string becomes its lines, each a list of Tok.
export async function tokenize(lang: string, codes: string[]): Promise<Tok[][][] | null> {
  if (!loaders[lang] || codes.reduce((n, c) => n + c.length, 0) > MAX_CHARS) return null
  await load(lang)
  const h = await highlighter!
  return codes.map((code) =>
    h.codeToTokensBase(code, { lang, theme: 'hiedra', tokenizeMaxLineLength: MAX_LINE }).map((line) =>
      line.map((tok) => {
        const out: Tok = { t: tok.content }
        const c = tok.color?.startsWith(prefix) ? tok.color.slice(prefix.length, -1) : ''
        if (c && c !== 'fg') out.c = c
        if (tok.fontStyle && tok.fontStyle > 0) out.f = tok.fontStyle
        return out
      }),
    ),
  )
}
