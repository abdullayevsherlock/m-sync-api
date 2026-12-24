// node page/build.mjs → index.html. Reads the real code of every option, so the page can't disagree with it.
import { readFileSync, readdirSync, writeFileSync } from 'node:fs'
import { join, relative, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'
import { options, pick } from './options.mjs'

const lab = join(dirname(fileURLToPath(import.meta.url)), '..')
const generated = f => /\.gen\.go$|\/lrn\/db\//.test('/' + f)
const test = f => f.endsWith('_test.go')
const lines = s => s.split('\n').filter(l => l.trim()).length
const sum = fs => fs.reduce((n, f) => n + lines(f.text), 0)

const data = options.map(o => {
  const root = join(lab, o.dir)
  const files = readdirSync(root, { recursive: true, withFileTypes: true })
    .filter(e => e.isFile())
    .map(e => relative(root, join(e.parentPath, e.name)))
    .sort((a, b) => dirname(a).localeCompare(dirname(b)) || a.localeCompare(b))
    .map(path => ({ path, gen: generated(path), test: test(path), text: readFileSync(join(root, path), 'utf8') }))
  if (!files.some(f => f.path === o.open)) throw new Error(`${o.dir}: no ${o.open}`)
  const own = files.filter(f => !f.gen && !f.test)
  return {
    ...o, id: o.dir[0], pick: o.dir === pick, files,
    lines: sum(own), count: own.length, gen: sum(files.filter(f => f.gen)),
    touch: own.filter(f => /sub_?id/i.test(f.text)).map(f => f.path),
  }
})

const page = readFileSync(join(lab, 'page/page.html'), 'utf8')
writeFileSync(join(lab, 'index.html'), page.replace('"DATA"', () => JSON.stringify(data).replaceAll('<', '\\u003c')))
for (const o of data) console.log(o.id, o.name, `lines=${o.lines} files=${o.count} gen=${o.gen} field=${o.touch.length}`, o.touch.join(' '))
