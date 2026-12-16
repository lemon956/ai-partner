const find = selector => document.querySelector(selector)
const menu = find('.menu')
const panel = find('dialog')
const field = find('input')
const results = find('#results')
const sidebar = find('#sidebar')

function showMenu(open) {
  document.body.classList.toggle('open', open)
  menu.setAttribute('aria-expanded', String(open))
  menu.setAttribute('aria-label', open ? '关闭导航' : '打开导航')
}
menu.onclick = () => showMenu(!document.body.classList.contains('open'))
document.addEventListener('click', e => {
  if (!sidebar.contains(e.target) && !menu.contains(e.target)) showMenu(false)
})
window.addEventListener('resize', () => { if (window.innerWidth > 880) showMenu(false) })
const current = sidebar.querySelector('[aria-current]')
if (current) sidebar.scrollTop = current.offsetTop - sidebar.clientHeight / 2

function search() {
  const q = field.value.trim().toLowerCase()
  results.replaceChildren()
  const rows = window.partnerIndex.map(item => {
    const title = item.Title.toLowerCase()
    const score = !q ? +!item.URL.includes('#') : title === q ? 5 : title.includes(q) ? 4 :
      item.Page.toLowerCase().includes(q) ? 2 : +item.Text.toLowerCase().includes(q)
    return { item, score }
  }).filter(x => x.score).sort((a,b) => b.score - a.score)
  for (const { item } of rows.slice(0,40)) {
    const a = document.createElement('a')
    const small = document.createElement('small')
    small.textContent = item.Page
    a.href = item.URL
    a.append(small,item.Title)
    a.onclick = () => panel.close()
    results.append(a)
  }
  if (!rows.length) results.textContent = '没有找到相关内容，请换个关键词。'
  results.scrollTop = 0
}
function openSearch() {
  showMenu(false)
  search()
  panel.showModal()
  field.select()
}
if (!navigator.platform.includes('Mac')) find('kbd').textContent = 'Ctrl K'
field.oninput = search
find('#open-search').onclick = openSearch
panel.onclick = event => { if (event.target === panel) panel.close() }
document.addEventListener('keydown', e => {
  if (e.key === 'Escape') showMenu(false)
  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
    e.preventDefault()
    openSearch()
  }
  if (e.target === field && e.key === 'Enter' && !e.isComposing) {
    e.preventDefault()
    results.querySelector('a')?.click()
  }
})
const headings = [...document.querySelectorAll('article h2')]
const links = headings.map(heading => {
  const a = document.createElement('a')
  a.href = '#' + heading.id
  a.textContent = heading.textContent
  find('.toc').append(a)
  return a
})
function highlight() {
  const index = headings.findLastIndex(h => h.getBoundingClientRect().top <= 125)
  links.forEach((a,i) => a.classList.toggle('active',i === index))
}
window.addEventListener('scroll',highlight,{passive:true})
highlight()
for (const a of document.querySelectorAll('a[href="compose.yaml"]')) a.download = 'compose.yaml'
for (const pre of document.querySelectorAll('pre')) {
  const button = document.createElement('button')
  button.textContent = '复制'
  button.onclick = async () => {
    try {
      await navigator.clipboard.writeText(pre.querySelector('code').textContent)
      button.textContent = '已复制'
    } catch {
      button.textContent = '请手动复制'
    }
    setTimeout(() => button.textContent = '复制',2000)
  }
  pre.append(button)
}
