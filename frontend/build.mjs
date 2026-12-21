import { createHash } from 'node:crypto'
import fs from 'node:fs'
import path from 'node:path'

const output = path.join('dist', 'site')
fs.mkdirSync(output, { recursive: true })
fs.cpSync('assets', path.join(output, 'assets'), { recursive: true })
const files = {
    'styles.css': 'styles.css',
    'dist/songs.js': 'dist/songs.js',
    'dist/main.js': 'dist/main.js',
    'hls.js': 'node_modules/hls.js/dist/hls.min.js',
}
const names = {}
for (const [name, source] of Object.entries(files)) {
    const data = fs.readFileSync(source)
    const hash = createHash('sha256').update(data).digest('hex').slice(0, 12)
    const filename = `${path.basename(name, path.extname(name))}.${hash}${path.extname(name)}`
    fs.writeFileSync(path.join(output, filename), data)
    names[name] = filename
}
for (const page of ['index.html', 'upload.html']) {
    let html = fs.readFileSync(page, 'utf8')
    for (const [source, name] of Object.entries(names))
        html = html.replaceAll(source, name)
    if (page === 'index.html')
        html = html.replace(
            '<script type="module"',
            `<script src="${names['hls.js']}"></script>\n        <script type="module"`
        )
    fs.writeFileSync(path.join(output, page), html)
}
