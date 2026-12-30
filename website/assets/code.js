// 渐进增强文档中的代码示例。未启用脚本时，Markdown 的终端标签和两套命令仍然可读。
(() => {
  const template = document.querySelector('#code-frame')
  const shellKey = 'partner-docs-shell'
  const samples = []
  const labels = { dotenv: '.env', yaml: 'YAML', json: 'JSON', http: 'HTTP', sql: 'SQL', text: '纯文本' }

  // 仅标出教程里常见的命令、参数和配置项。未识别的部分按原文显示，不把示例作为 HTML 解析。
  const tokens = /#[^\n]*|"(?:\\.|[^"\\])*"|'[^']*'|https?:\/\/[^\s]+|\$?[\w./-]+|&&|\|\|/g
  function tokenStyle(token, before, after, shell) {
    if (token.startsWith('#')) return 'comment'
    if (/^["']/.test(token)) return !shell && after.startsWith(':') ? 'key' : 'string'
    if (/^https?:/.test(token)) return 'string'
    if (/^\d+(\.\d+)?$/.test(token)) return 'number'
    if (!shell) {
      if (/^[:=]/.test(after)) return 'key'
      if (/^(true|false|null|CREATE|EXTENSION|IF|NOT|EXISTS|POST|GET)$/.test(token)) return 'keyword'
      return 'string'
    }
    if (/^(if|then|fi|and|or|end|not|else|export|set|unset|&&|\|\|)$/.test(token)) return 'keyword'
    if (token.startsWith('-')) return 'flag'
    if (after.startsWith('=') || token.startsWith('$')) return 'variable'
    if (!before.trim() || /(?:\(|\b(?:sudo|and|or|not)\s+)$/.test(before)) return 'key'
  }

  // printf 参数里可能连着多项配置。允许浏览器在转义序列后折行，保留原始的反斜杠和 n。
  function tokenSpan(token, style) {
    const part = document.createElement('span')
    part.className = 'token-' + style
    if (style === 'string' && token.includes('\\n')) {
      token.split('\\n').forEach((value, i) => {
        if (i) part.append('\\n', document.createElement('wbr'))
        part.append(value)
      })
    } else {
      part.textContent = token
    }
    return part
  }

  // 行号通过 CSS 生成，源文本的空格、换行和转义符在选取和复制时保持不变。
  function highlightCode(code) {
    const lang = code.className.replace(/^language-/, '')
    const shell = ['bash', 'sh', 'fish'].includes(lang)
    if (!shell && (!Object.hasOwn(labels, lang) || lang === 'text')) return
    const lines = code.textContent.match(/[^\n]*\n|[^\n]+$/g) || []
    code.classList.toggle('numbered', lines.length >= 3)
    code.replaceChildren()
    lines.forEach((line, i) => {
      const row = document.createElement('span')
      row.dataset.line = i + 1
      const indent = line.length - line.trimStart().length
      if (indent) row.style.setProperty('--indent', indent + 'ch')
      let offset = 0
      for (const match of line.matchAll(tokens)) {
        const [token] = match
        const end = match.index + token.length
        const style = tokenStyle(token, line.slice(0, match.index), line.slice(end), shell)
        if (!style) continue
        row.append(line.slice(offset, match.index))
        // 窄屏的 .env 允许整个值换到下一行，避免把 IP 的最后几位单独挤出去。
        if (lang === 'dotenv' && line[match.index - 1] === '=') row.append(document.createElement('wbr'))
        row.append(tokenSpan(token, style))
        offset = end
      }
      row.append(line.slice(offset))
      code.append(row)
    })
  }

  function savedShell() {
    try { return localStorage.getItem(shellKey) === 'fish' ? 'fish' : 'bash' }
    catch { return 'bash' }
  }

  // 两种终端用不同命令时直接替换整段 pre，保证同一时间只有一份代码可见、可选中。
  function setShell(value) {
    for (const { frame, versions, buttons } of samples) {
      const active = frame.querySelector('pre')
      if (active !== versions[value]) {
        active.replaceWith(versions[value])
        resetCopy(frame.querySelector('.copy'))
      }
      for (const button of buttons) button.setAttribute('aria-pressed', button.value === value)
    }
  }

  function resetCopy(button) {
    clearTimeout(button.timer)
    button.classList.remove('copied')
    button.querySelector('span').textContent = '复制'
  }

  function enableCopy(frame) {
    const button = frame.querySelector('.copy')
    button.onclick = async () => {
      const code = frame.querySelector('pre code')
      resetCopy(button)
      try {
        await navigator.clipboard.writeText(code.textContent.replace(/\n$/, ''))
        if (!code.isConnected) return
        button.classList.add('copied')
        button.querySelector('span').textContent = '已复制'
      } catch {
        if (!code.isConnected) return
        window.getSelection()?.selectAllChildren(code)
        button.querySelector('span').textContent = '请手动复制'
      }
      button.timer = setTimeout(() => resetCopy(button), 2000)
    }
  }

  for (const pre of document.querySelectorAll('article pre')) {
    const code = pre.querySelector('code')
    if (!pre.isConnected || !code) continue
    const label = pre.previousElementSibling
    const shared = code.matches('.language-sh') && label?.textContent === 'Bash / Zsh · Fish'
    const fishLabel = pre.nextElementSibling
    const fish = fishLabel?.nextElementSibling
    const fishCode = code.matches('.language-bash') && label?.textContent === 'Bash / Zsh'
      && fishLabel?.textContent === 'Fish' && fish?.matches('pre')
      && fish.querySelector('code.language-fish')
    const frame = template.content.firstElementChild.cloneNode(true)
    const group = frame.querySelector('.code-shell')
    const language = frame.querySelector('.code-language')
    if (shared || fishCode) {
      label.remove()
      language.remove()
      if (fishCode) {
        highlightCode(fishCode)
        fishLabel.remove()
        fish.remove()
      }
      samples.push({ frame, versions: { bash: pre, fish: shared ? pre : fish }, buttons: group.querySelectorAll('button') })
      group.onclick = event => {
        const button = event.target.closest('button')
        if (!button || button.getAttribute('aria-pressed') === 'true') return
        // 前面的脚本行数可能随终端变化，保持本次点击的位置稳定。
        const top = button.getBoundingClientRect().top
        setShell(button.value)
        window.scrollBy(0, button.getBoundingClientRect().top - top)
        try { localStorage.setItem(shellKey, button.value) } catch { /* 只在本页生效 */ }
      }
    } else {
      group.remove()
      const lang = code.className.replace(/^language-/, '')
      language.append(Object.hasOwn(labels, lang) ? labels[lang] : lang.toUpperCase() || '代码')
    }
    highlightCode(code)
    pre.before(frame)
    frame.append(pre)
    enableCopy(frame)
  }
  setShell(savedShell())
  window.addEventListener('pageshow', event => {
    if (event.persisted) setShell(savedShell())
  })
})()
