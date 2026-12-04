// Runs the highlighter off the UI thread; see highlight.ts.
import { tokenize } from './hlcore'

self.onmessage = async (e: MessageEvent<{ id: number; lang: string; codes: string[] }>) => {
  const { id, lang, codes } = e.data
  try {
    self.postMessage({ id, result: await tokenize(lang, codes) })
  } catch (err) {
    self.postMessage({ id, result: null, error: String(err) })
  }
}
