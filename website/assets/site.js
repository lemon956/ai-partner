const find = selector => document.querySelector(selector)
const menu = find('.menu')
const panel = find('#search-dialog')
const field = panel.querySelector('input')
const results = find('#results')
const sidebar = find('#sidebar')

// 移动端导航展开状态同时反映到页面样式和无障碍属性，关闭后恢复正文交互。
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

// 窄屏下网关参数表按场景纵向阅读。列名取自文档本身，避免另维护一套端口说明。
for (const table of document.querySelectorAll('article:is([data-guide="gateway"],[data-guide="gateway-admin"],[data-guide="lan-https"]) table')) {
  const headers = table.tHead?.rows[0]?.cells
  if (!headers) continue
  for (const cell of table.querySelectorAll('tbody td')) {
    cell.dataset.field = headers[cell.cellIndex].textContent
  }
  table.classList.add('gateway-fields')
}

// 从静态站构建出的索引查找页面，无需向栖伴的个人服务发送查询内容。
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
  if (!preview.open && (e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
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
const shellKey = 'partner-docs-shell'
const shellSamples = []
function savedShell() {
  try {
    return localStorage.getItem(shellKey) === 'fish' ? 'fish' : 'bash'
  } catch {
    return 'bash'
  }
}

// 按当前选择显示对应终端的命令示例，切换 Shell 后同步更新各处代码块。
function setShell(shell) {
  for (const { code, versions, buttons } of shellSamples) {
    code.textContent = versions[shell]
    code.className = 'language-' + shell
    for (const option of buttons) option.setAttribute('aria-pressed', String(option.value === shell))
  }
}

// 复制按钮读取对应代码块的实际文本，避免带上界面标记和其他终端的命令。
function copyButton(code) {
  const button = document.createElement('button')
  button.type = 'button'
  button.className = 'copy'
  button.textContent = '复制'
  button.setAttribute('aria-live', 'polite')
  let timer
  button.onclick = async () => {
    try {
      await navigator.clipboard.writeText(code.textContent.replace(/\n$/, ''))
      button.textContent = '已复制'
    } catch {
      button.textContent = '请手动复制'
    }
    clearTimeout(timer)
    timer = setTimeout(() => button.textContent = '复制', 2000)
  }
  return button
}

// Keep both Markdown examples readable on GitHub and when JS is disabled.
for (const pre of document.querySelectorAll('article pre')) {
  if (!pre.isConnected) continue
  const code = pre.querySelector('code')
  const label = pre.previousElementSibling
  const shared = code.matches('.language-sh') && label?.textContent === 'Bash / Zsh · Fish'
  const fishLabel = pre.nextElementSibling
  const fishCode = fishLabel?.nextElementSibling?.querySelector('code.language-fish')
  const pair = code.matches('.language-bash') && label?.textContent === 'Bash / Zsh'
    && fishLabel?.textContent === 'Fish' && fishCode
  const copy = copyButton(code)
  if (!shared && !pair) {
    pre.append(copy)
    continue
  }
  const versions = { bash: code.textContent, fish: shared ? code.textContent : fishCode.textContent }
  label.remove()
  if (pair) {
    fishLabel.remove()
    fishCode.closest('pre').remove()
  }
  const box = document.createElement('div')
  box.className = 'shell-sample'
  const bar = document.createElement('div')
  bar.className = 'shell-bar'
  const group = document.createElement('div')
  group.setAttribute('role', 'group')
  group.setAttribute('aria-label', '选择终端，整页命令同步切换')
  for (const [value, title] of [['bash','Bash / Zsh'], ['fish','Fish']]) {
    const button = document.createElement('button')
    button.type = 'button'
    button.textContent = title
    button.value = value
    button.onclick = () => {
      const top = button.getBoundingClientRect().top
      setShell(value)
      // Keep the clicked control in place when preceding commands change height.
      window.scrollBy(0, button.getBoundingClientRect().top - top)
      try { localStorage.setItem(shellKey, value) } catch { /* page-only choice */ }
    }
    group.append(button)
  }
  bar.append(group, copy)
  pre.before(box)
  box.append(bar, pre)
  shellSamples.push({ code, versions, buttons: group.children })
}
setShell(savedShell())
window.addEventListener('pageshow', event => {
  if (event.persisted) setShell(savedShell())
})

// An enlarged screenshot can be scrolled at its original resolution on phones.
const preview = find('#preview')
const previewImage = find('.preview-window img')
const resize = find('#resize-preview')
// 放大查看截图时调整当前图片的显示比例，关闭后恢复文档的正常滚动。
function setZoom(zoomed) {
  preview.classList.toggle('zoomed', zoomed)
  resize.textContent = zoomed ? '适应窗口' : '放大'
  preview.querySelector('.preview-window').scrollTo(0, 0)
}
resize.onclick = previewImage.onclick = () => setZoom(!preview.classList.contains('zoomed'))
find('#close-preview').onclick = () => preview.close()
preview.onclick = event => { if (event.target === preview) preview.close() }
for (const img of document.querySelectorAll('article img')) {
  const trigger = document.createElement('button')
  trigger.type = 'button'
  trigger.className = 'guide-image'
  trigger.setAttribute('aria-haspopup', 'dialog')
  trigger.setAttribute('aria-label', '放大查看' + img.alt)
  const label = document.createElement('span')
  label.textContent = '放大查看 ↗'
  img.replaceWith(trigger)
  trigger.append(img,label)
  trigger.onclick = () => {
    find('#preview-title').textContent = previewImage.alt = img.alt
    previewImage.src = img.src
    preview.showModal()
    setZoom(window.innerWidth <= 650)
    find('#close-preview').focus()
  }
}
