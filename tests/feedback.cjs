// Run from project root with node tests/feedback.cjs. No external packages.
const assert = require('node:assert/strict')
const vm = require('node:vm')
const fs = require('node:fs')
const read = name => fs.readFileSync('static/javascript/' + name + '.js', 'utf8')
const tick = () => new Promise(resolve => setImmediate(resolve))
class Element {
  children = []
  value = ''
  set innerHTML(_) { throw Error('Unexpected HTML rendering') }
  setAttribute(k,v) { this[k] = v }
  addEventListener(k,v) { this[k] = v }
  append(...nodes) { for (const n of nodes) { this.children.push(n); n.parent = this } }
  replaceChildren(...nodes) { this.children = []; this.append(...nodes) }
  remove() { this.parent.children = this.parent.children.filter(n => n !== this) }
  get childElementCount() { return this.children.length }
}
const text = '<b>Review & name</b>'
let saved = false
let reviews = []
async function fetch(path, opts = {}) {
  if (opts.method && opts.method !== 'GET') assert.equal(opts.headers.get('X-CSRF-Token'), 'token')
  let result
  if (path === '/csrf-token') result = {csrf_token:'token'}
  else if (path === '/auth/me') result = {id:1, role:'customer'}
  else if (path === '/api/wishlist') result = saved ? [{id:2, name:text, stock:3, price:25000}] : []
  else if (path === '/api/wishlist/2') result = {saved: saved = opts.method === 'PUT'}
  else if (path === '/api/products/2/reviews') {
    if (opts.method === 'PUT') reviews = [{user_id:1, name:text, ...JSON.parse(opts.body)}]
    if (opts.method === 'DELETE') reviews = []
    result = {reviews, count:reviews.length, average:reviews[0]?.rating || 0}
  } else throw Error(path)
  return {ok:true, json:async () => result}
}
async function page(name) {
  const html = fs.readFileSync('templates/' + name + '.html', 'utf8')
  const nodes = Object.fromEntries(Array.from(html.matchAll(/ id="([^"]+)"/g), m => [m[1], new Element()]))
  const context = {fetch, Headers, URL, location:{pathname:'/products/2'}, confirm:()=>true,
    document:{getElementById:id=>nodes[id], createElement:()=>new Element()}}
  context.window = context
  vm.runInNewContext(read('csrf') + ';\n' + read('feedback'),context)
  await tick()
  return nodes
}
async function test() {
  const p = await page('product-detail')
  await p.saveProduct.click()
  assert(saved)
  for (const rating of [5,3]) {
    p.stars.children[rating-1].click()
    p.comment.value = text
    p.reviewForm.submit({preventDefault(){}})
    await tick()
    assert.equal(p.reviewList.childElementCount,1)
    assert.equal(p.reviewList.children[0].children[2].textContent,text)
    assert(p.summary.textContent.includes(rating+'.0'))
  }
  p.deleteReview.click()
  await tick()
  assert.equal(p.reviewList.childElementCount,0)
  const w = await page('wishlist')
  assert.equal(w.wishlist.children[0].children[0].children[2].textContent,text)
  await w.wishlist.children[0].children[1].click()
  assert(!saved)
  assert.equal(w.wishlist.childElementCount,0)
  console.log('PASS: wishlist, review, rating, edit, deletion, literal text, CSRF header (mock API)')
}
test().catch(e => { console.error(e); process.exitCode = 1 })
