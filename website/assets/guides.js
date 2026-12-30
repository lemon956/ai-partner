// 只增强原理页。模块说明、题目、来源和判题条件均来自同一份 Markdown，
// 禁用脚本、打印或在 GitHub 阅读时仍可直接看到原文。演示不会请求用户的服务。
(() => {
  const article = document.querySelector('article[data-guide]')
  const guide = article.dataset.guide
  const el = (tag, cls = '', label = '') => {
    const node = document.createElement(tag)
    if (cls) node.className = cls
    if (label) node.textContent = label
    return node
  }
  const button = (label, cls) => {
    const node = el('button', cls, label)
    node.type = 'button'
    return node
  }
  const group = label => {
    const box = el('div', 'demo-options')
    box.setAttribute('role', 'group')
    box.setAttribute('aria-label', label)
    return box
  }
  const select = (items, n) => items.forEach((item, i) =>
    item.setAttribute('aria-pressed', String(i === n)))

  // 简短的节点标题旁配合图标。图标为装饰，语义和选择状态由按钮文字呈现。
  const drawings = {
    hub:'M9 9h6v6H9zM12 3v6m0 6v6M3 12h6m6 0h6M10 3h4M3 10v4m18-4v4M10 21h4',
    screen:'M3 4h18v13H3zM12 17v4M8 21h8M7 9l2 2-2 2m5 0h4',
    route:'M12 21v-6q0-5-5-5H4m4-4-4 4 4 4m4 1V9q0-5 5-5h3m-3-3 3 3-3 3',
    plug:'M9 7V2m6 5V2M5 7h14m-13 0v4a6 6 0 0 0 12 0V7m-6 10v5',
    chart:'M3 3v18h18M8 16v-5m5 5V5m5 11V9',
    globe:'M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0M3 12h18M12 3Q4 12 12 21 20 12 12 3Z',
    chat:'M20 14a4 4 0 0 1-4 4H9l-5 3v-6a4 4 0 0 1-1-3V8a4 4 0 0 1 4-4h9a4 4 0 0 1 4 4z M8 9h7M8 13h4',
    pages:'M12 6Q8 3 2 5v14q6-2 10 1 4-3 10-1V5q-6-2-10 1v14',
    tools:'M3 6h11m4 0h3M3 12h3m4 0h11M3 18h10m4 0h4M14 4v4m-8 2v4m7 2v4',
    spark:'m10 4 2.5 6.5L19 13l-6.5 2.5L10 22l-2.5-6.5L1 13l6.5-2.5Z M19 2v6m-3-3h6',
    save:'M5 4q7-2 14 0v17l-7-5-7 5Z M9 10l2 2 4-4',
    note:'M13 4H5a2 2 0 0 0-2 2v13q0 2 2 2h13q2 0 2-2v-7M9 12l9-9q2-2 4 2l-9 9-5 2z',
    time:'M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0M12 7v5l4 2',
    db:'M4 6a8 3 0 1 0 16 0 8 3 0 1 0-16 0v12c0 4 16 4 16 0V6M4 12c0 4 16 4 16 0',
    index:'M3 7l9-4 9 4-9 4zM3 12l9 4 9-4M3 17l9 4 9-4',
    search:'M17 10a7 7 0 1 1-14 0 7 7 0 0 1 14 0m-2 5 6 6',
    sort:'M3 6h13M3 12h9M3 18h6M18 10v11l-3-3m3 3 3-3',
    shield:'M12 2l8 3v6q0 7-8 11-8-4-8-11V5zM8 12l3 3 5-6',
    phone:'M8 2h8q3 0 3 3v14q0 3-3 3H8q-3 0-3-3V5q0-3 3-3M11 18h2',
    mic:'M9 5a3 3 0 0 1 6 0v6a3 3 0 0 1-6 0zM5 10a7 7 0 0 0 14 0M12 17v5M9 22h6',
    wave:'M3 10v4m4-8v12m5-16v20m5-16v12m4-8v4',
    stop:'M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0M9 9h6v6H9z',
    check:'M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0M8 12l3 3 5-6',
    play:'M6 4v16l13-8Z', pause:'M8 5v14M16 5v14',
    back:'m15 6-6 6 6 6', next:'m9 6 6 6-6 6', again:'M3 11a9 9 0 1 1 2 7M3 5v6h6'
  }
  function icon(name) {
    const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg')
    const path = document.createElementNS(svg.namespaceURI, 'path')
    svg.setAttribute('viewBox', '0 0 24 24')
    svg.setAttribute('aria-hidden', 'true')
    path.setAttribute('d', drawings[name] || drawings.chat)
    svg.append(path)
    return svg
  }
  const reduced = matchMedia('(prefers-reduced-motion: reduce)')
  function vector(tag, attrs = {}) {
    const node = document.createElementNS('http://www.w3.org/2000/svg',tag)
    for (const [key,value] of Object.entries(attrs)) node.setAttribute(key,value)
    return node
  }
  const clamp = (v,min,max) => Math.max(min,Math.min(v,max))

  // 使用真实的经过时间，切换目标时从当前画面继续，避免快速拖动时跳回起点。
  function tween(duration, draw, done) {
    const start = performance.now()
    let id
    function tick(time) {
      const t = clamp((time-start)/duration,0,1)
      draw(t)
      if (t<1) id = requestAnimationFrame(tick)
      else done?.()
    }
    id = requestAnimationFrame(tick)
    return () => cancelAnimationFrame(id)
  }
  const smooth = t => t*t*(3-2*t)

  // 原理页将一张依赖图与 Markdown 中的同名模块配对。模块职责
  // 始终来自正文。用户能直接看到全图，选中模块后，沿接口方向持续显示数据流。
  function diagram() {
    const data = document.getElementById('architecture')
    const source = article.querySelector(':scope > blockquote')
    if (!source || !data) return
    const {title, nodes, bands, edges} = JSON.parse(data.textContent)
    const details = new Map()
    for (const row of source.querySelectorAll('li')) {
      const name = row.querySelector('strong')?.textContent
      if (name) details.set(name,row.textContent.slice(name.length).trim())
    }
    if (nodes.some(([name]) => !details.has(name))) return

    const figure = el('figure','architecture enhanced')
    const header = el('div','arch-header')
    const heading = el('strong','',title)
    figure.setAttribute('aria-label',title+' · 模块关系图')
    const legend = el('div','arch-legend')
    for (const [kind, label] of [['one','流向'],['both','双向'],['async','异步']]) {
      if (!edges.some(([,,,mode='one']) => mode === kind)) continue
      const item = el('span',kind,label)
      const arrow = vector('svg',{viewBox:'0 0 25 12','aria-hidden':true})
      arrow.append(vector('path',{d:'M2 6H23'}),vector('path',{d:'M19 2l4 4-4 4'+(kind==='both'?'M6 2L2 6l4 4':'')}))
      item.prepend(arrow)
      legend.append(item)
    }
    header.append(heading,legend)
    const stage = el('div','arch-stage')
    const svg = vector('svg',{class:'arch-wires','aria-hidden':true})
    const info = el('figcaption','arch-info')
    info.setAttribute('aria-live','polite')
    info.id = 'module-info'
    const index = new Map()
    const rowCount = 1+Math.max(...nodes.map(n=>n[4]))
    stage.style.setProperty('--rows',rowCount)
    // 横坐标、宽度按画布百分比，纵坐标按行。分组只表示归属，不代表执行顺序。
    function place(item, x, w, row) {
      item.style.left = x+'%'
      item.style.width = w+'%'
      item.style.setProperty('--row',row)
      stage.append(item)
    }
    for (const [name,x,w,first,last,tint] of bands) {
      const band = el('div','arch-band '+tint+(x>=50?' right':''))
      band.append(el('span','',name))
      band.style.setProperty('--span',last-first+1)
      place(band,x,w,first)
    }
    stage.append(svg)
    for (const [name,caption,symbol,x,row,w,tone=''] of nodes) {
      const node = button('','arch-node '+tone)
      const label = el('span')
      label.append(el('b','',name),el('small','',caption))
      node.append(icon(symbol),label)
      node.setAttribute('aria-controls',info.id)
      node.setAttribute('aria-label',name+'，'+caption)
      node.addEventListener('click',()=>choose(current===name ? null : name))
      place(node,x,w,row)
      index.set(name,node)
    }

    // 连线和标签分层，箭头在两端的边缘停靠。多条支路从不同端口出发，
    // 同一行的短边只保留方向，选中时持续强调相连的路径。
    const defs = vector('defs')
    const wires = vector('g')
    const motion = vector('g',{class:'arch-motion'})
    const labels = vector('g')
    for (const color of ['base','active']) {
      const marker = vector('marker',{id:'to-'+color,orient:'auto-start-reverse',
        markerUnits:'userSpaceOnUse',markerWidth:9,markerHeight:10,refX:8,refY:5})
      marker.append(vector('path',{d:'M1 1L8 5L1 9Z',class:'tip '+color}))
      defs.append(marker)
    }
    svg.append(defs,wires,motion,labels)
    const paths = edges.map(([from,to,label,kind='one',bend],i)=>{
      const shape = vector('path',{id:'arch-edge-'+i})
      defs.append(shape)
      const path = vector('use',{href:'#'+shape.id,class:'wire '+kind})
      const text = vector('text',{'text-anchor':'middle',dy:4})
      text.textContent = label
      wires.append(path)
      labels.append(text)
      return {from,to,kind,bend,shape,path,text}
    })
    function layout() {
      const rect = stage.getBoundingClientRect()
      if (!rect.width) return
      const boxes = new Map()
      for (const [name,node] of index) {
        const {left,top,width,height} = node.getBoundingClientRect()
        boxes.set(name,{x:left-rect.left+width/2,y:top-rect.top+height/2,w:width/2,h:height/2})
      }
      // 同一高度的多条支路在窄屏可能会挤在一起。按字宽放置标签，
      // 空间不足时优先保留箭头和模块名称。
      const occupied = []
      for (const {from,to,shape,text,bend} of paths) {
        const a = boxes.get(from), b = boxes.get(to)
        const dx = Math.sign(b.x-a.x), dy = Math.sign(b.y-a.y)
        const across = !dy || bend==='side'
        const half = text.getComputedTextLength()/2+4
        let x = (a.x+b.x)/2, y = (a.y+b.y)/2, line, show = true
        if (bend==='rail') {
          const left = rect.width*.013, radius = Math.min(10,(a.x-a.w-left)/2)
          line = 'M'+(a.x-a.w-1)+' '+a.y+'H'+(left+radius)+'q-'+radius+' 0 -'+radius+' '+radius+
            'V'+(b.y-radius)+'q0 '+radius+' '+radius+' '+radius+'H'+(b.x-b.w-1)
          show = false
        } else if (across) {
          const start = a.x+dx*(a.w+1), end = b.x-dx*(b.w+1)
          x = (start+end)/2
          line = 'M'+start+' '+a.y+'C'+x+' '+a.y+' '+x+' '+b.y+' '+end+' '+b.y
          show = Math.abs(end-start)>2*half+12
        } else {
          const offset = Math.min(22,rect.width*.032,Math.abs(b.x-a.x)*.25)
          const start = a.x+dx*offset, end = b.x-dx*offset
          line = 'M'+start+' '+(a.y+dy*(a.h+1))+'C'+start+' '+y+' '+end+' '+y+' '+end+' '+(b.y-dy*(b.h+1))
          // 大幅斜向分支的标注靠近外侧端点，为中间的直线保留空间。
          if (Math.abs(start-end)>rect.width*.18) {
            const outer = Math.abs(a.x-rect.width/2)>Math.abs(b.x-rect.width/2) ? start : end
            x += (outer-x)*.54
            y += (outer===start?-dy:dy)*3
          }
        }
        if (occupied.some(p=>Math.abs(y-p.y)<18 && Math.abs(x-p.x)<half+p.half)) show = false
        if (show) occupied.push({x,y,half})
        shape.setAttribute('d',line)
        text.setAttribute('x',x)
        text.setAttribute('y',y)
        text.style.visibility = show ? 'visible' : 'hidden'
      }
    }

    let current = null
    function choose(name) {
      current = name
      const related = new Set([name])
      motion.replaceChildren()
      for (const {from,to,kind,path,text} of paths) {
        const match = name===from || name===to
        const marker = match?'url(#to-active)':'url(#to-base)'
        path.setAttribute('marker-end',marker)
        if (kind==='both') path.setAttribute('marker-start',marker)
        for (const item of [path,text]) {
          item.classList.toggle('faded',!!name&&!match)
          item.classList.toggle('connected',match)
        }
        if (!match) continue
        related.add(from===name ? to : from)
        // 额外的流动层不修改原有箭头和虚线，双向接口同时显示请求与返回。
        // 用 use 引用路径，调整窗口后流动层和底图会一起更新。
        for (const reverse of kind==='both'?[false,true]:[false]) {
          motion.append(vector('use',{href:path.getAttribute('href'),class:reverse?'reverse':'forward'}))
        }
      }
      for (const [id,node] of index) {
        node.setAttribute('aria-pressed',String(id===name))
        node.classList.toggle('faded',!!name&&!related.has(id))
      }
      info.replaceChildren(el('p','',name?details.get(name):source.querySelector('p').textContent))
      if (name) info.prepend(el('strong','',name))
    }
    figure.addEventListener('keydown',e=>{
      if (current && e.key==='Escape') {
        index.get(current).focus({preventScroll:true})
        choose(null)
      }
    })
    stage.addEventListener('click',e=>{
      if (current && !e.target.closest('button')) choose(null)
    })
    figure.append(header,stage,info)
    source.before(figure)
    choose(null)
    layout()
    new ResizeObserver(layout).observe(stage)
    source.classList.add('guide-source')
  }

  // 题目及其正反证据由文档表格提供。模拟只检查用户选出的来源集合，不执行真实评测。
  function grading() {
    const heading = article.querySelector('#试着判一道题')
    const history = heading?.nextElementSibling?.nextElementSibling
    const questions = history?.nextElementSibling
    if (!history?.tBodies || !questions?.tBodies) return
    const rows = table => [...table.tBodies[0].rows].map(r => [...r.cells].map(c => c.textContent))
    const items = rows(questions)
    const box = el('section','quiz enhanced')
    const modes = group('选择题目')
    const title = el('div','quiz-question')
    const choices = group('选择送入回答的地点证据')
    choices.className = 'quiz-choices'
    const outcome = el('div','quiz-result')
    outcome.setAttribute('role','status')
    const selected = new Set(items[0][2].match(/#\d+/g))
    let index = 0
    const facts = rows(history)
    const names = refs => facts.filter(([,id]) => refs.includes(id)).map(([, ,name])=>name).join('、')
    function update() {
      const [id,question,need,avoid] = items[index]
      select([...modes.children], index)
      title.replaceChildren(el('span','',id), question)
      const missing = facts.filter(([,ref]) => need.split('、').includes(ref) && !selected.has(ref)).map(([,ref])=>ref)
      const leaks = [...selected].filter(ref => avoid.split('、').includes(ref))
      const pass = !missing.length && !leaks.length
      outcome.classList.toggle('success',pass)
      const note = []
      if (missing.length) note.push('还缺少'+names(missing))
      if (leaks.length) note.push('本题应排除'+names(leaks))
      outcome.replaceChildren(el('strong','',pass?'证据符合要求':'证据未通过'),
        pass?'本题需要的地点均已选中，也没有带入禁用地点。':note.join('，')+'。')
    }
    items.forEach((item,i) => {
      const tab = button(['问现址','比对起点和现址','问全部变更'][i] || item[0],'')
      tab.onclick = () => { index=i; update() }
      modes.append(tab)
    })
    facts.forEach(([day,id,name]) => {
      const entry = button('', 'quiz-choice')
      entry.append(el('small','',day+' · '+id),el('strong','',name),icon('check'))
      entry.setAttribute('aria-pressed',String(selected.has(id)))
      entry.onclick = () => {
        if (selected.has(id)) selected.delete(id)
        else selected.add(id)
        entry.setAttribute('aria-pressed',String(selected.has(id)))
        update()
      }
      choices.append(entry)
    })
    box.append(modes,title,el('p','quiz-hint','点选送入回答的证据。切换问题时保留你的选择。'),choices,outcome,
      el('small','quiz-meta','规则示意 · 假设来源和原文已核对、选中项均排在前五。这里不会调用模型。'))
    update()
    history.before(box)
    history.classList.add('guide-source')
    questions.classList.add('guide-source')
  }

  // 每项仍保留 Markdown 的论文原链接，切换题库不改变浏览器历史。
  function banks() {
    const table = article.querySelector('#六套题库 + p + table')
    if (!table) return
    const box = el('section','banks enhanced')
    const list = group('选择题库')
    list.className = 'bank-list'
    const detail = el('div','bank-detail')
    detail.setAttribute('aria-live','polite')
    const rows = [...table.tBodies[0].rows]
    rows.forEach((row,i) => {
      const [title,count,total,method,example,ref] = row.cells
      const item = button('','')
      item.append(title.textContent,el('span','',total.textContent+' 题'))
      item.onclick = () => {
        select([...list.children],i)
        const source = el('p','bank-source')
        source.append(el('b','','设计依据'),...ref.cloneNode(true).childNodes)
        detail.replaceChildren(el('small','',count.textContent+' 段历史 · '+total.textContent+' 道题'),
          el('strong','',title.textContent), el('p','',method.textContent),el('p','bank-example',example.textContent),source)
      }
      list.append(item)
    })
    list.firstChild.click()
    box.append(list,detail)
    table.before(box)
    table.classList.add('guide-source')
  }

  // 与后端 memoryDecay 同一组默认参数。只改变天数，不改变相关度和置信度。
  function decay() {
    const fallback = article.querySelector('#如何排序 ~ p:has(+ #可以调整什么)')
    if (!fallback) return
    const limit = 730
    const score = (d,stability) => 0.8*0.9*Math.pow(1+d/stability,-0.6)
    const box = el('section','decay enhanced')
    box.setAttribute('aria-label','记忆时间衰减演示')
    const head = el('div','decay-head')
    const title = el('label','','距上次确认')
    const time = el('strong')
    const play = button('','decay-play')
    const days = el('input')
    Object.assign(days,{type:'range',min:'0',max:String(limit),value:'90',id:'elapsed-days'})
    title.htmlFor = days.id
    title.append(time)
    head.append(title,play)
    const legend = group('选择重点对比的记忆类型，再次选择可查看全部')
    legend.className = 'decay-legend'
    const graph = vector('svg',{class:'decay-chart','aria-hidden':true})
    const defs = vector('defs')
    const grid = vector('g',{class:'decay-grid'})
    const layer = vector('g')
    const guideLine = vector('path',{class:'day-guide'})
    const cursor = vector('g',{class:'day-tag'})
    const tag = vector('text',{x:0,y:21,'text-anchor':'middle'})
    cursor.append(vector('rect',{x:-31,y:3,width:62,height:27,rx:13.5}),tag)
    const markers = vector('g')
    graph.append(defs,grid,layer,guideLine,markers,cursor)
    let width, height, active = -1, stop, running = false
    const left = 36, right = 15, top = 42
    const x = d => left+(width-left-right)*d/limit
    const y = v => top+(height-top-32)*(1-v/.8)
    const tracks = [
      ['事件',90,'#3277ae','circle'],['偏好',180,'#00958d','square'],['事实',360,'#bf692f','diamond']
    ].map(([kind,stability,color,shape],i)=>{
      const series = button('','decay-bar')
      series.setAttribute('aria-pressed','false')
      series.style.setProperty('--series',color)
      const value = el('strong')
      const label = el('span','',kind)
      label.prepend(el('i',shape))
      series.append(label,value)
      legend.append(series)
      const id = 'area-'+i
      const gradient = vector('linearGradient',{id,x2:0,y2:1})
      gradient.append(vector('stop',{'stop-color':color,'stop-opacity':.16}),
        vector('stop',{offset:1,'stop-color':color,'stop-opacity':0}))
      defs.append(gradient)
      const line = vector('path',{class:'plot',stroke:color})
      const fill = vector('path',{class:'plot-fill',fill:'url(#'+id+')'})
      const group = vector('g',{class:'series'})
      group.append(fill,line)
      layer.append(group)
      const point = vector('g',{class:'point',fill:color})
      const marker = shape==='circle' ? vector('circle',{r:5}) :
        vector('rect',{x:-5,y:-5,width:10,height:10,rx:1.5,transform:shape==='diamond'?'rotate(45)':''})
      marker.setAttribute('stroke','white')
      marker.setAttribute('stroke-width','2')
      point.append(vector('circle',{r:10,opacity:.16}),marker)
      markers.append(point)
      series.onclick = () => {
        active = active===i?-1:i
        tracks.forEach((t,j) => {
          t.series.setAttribute('aria-pressed',String(j===active))
          t.group.classList.toggle('muted',active!==-1 && j!==active)
          t.point.classList.toggle('muted',active!==-1 && j!==active)
        })
        if (active!==-1) markers.append(point)
      }
      return {kind,stability,series,value,group,line,fill,point}
    })
    const presets = group('跳到指定时间')
    presets.className = 'decay-presets'
    const offsets = [0,30,90,180,365,730]
    offsets.forEach((d,i) => {
      const preset = button(['今天','30 天','90 天','半年','1 年','2 年'][i],'')
      preset.onclick = () => {
        pause()
        const from = +days.value
        if (reduced.matches || d===from) return update(d)
        stop = tween(580, t=>update(Math.round(from+(d-from)*smooth(t))))
      }
      presets.append(preset)
    })

    function update(d) {
      days.value = d
      days.style.setProperty('--portion',(d*100/limit)+'%')
      time.textContent = d+' 天'
      tag.textContent = d+' 天'
      select([...presets.children],offsets.indexOf(d))
      const values = tracks.map(({kind,stability,point,value})=>{
        const v = score(d,stability)
        value.textContent = v.toFixed(2)
        if (width) point.setAttribute('transform','translate('+x(d)+' '+y(v)+')')
        return kind+' '+value.textContent
      })
      days.setAttribute('aria-valuetext',d+' 天，'+values.join('，'))
      if (!width) return
      guideLine.setAttribute('d','M'+x(d)+' 31 V'+y(0))
      cursor.setAttribute('transform','translate('+clamp(x(d),32,width-32)+' 0)')
    }
    // 坐标与字体使用 CSS 像素。调整宽度时重新绘制刻度，拖动时只移动三枚标记。
    function resize() {
      width = graph.clientWidth
      height = graph.clientHeight
      if (!width) return
      const text = (tx,ty,content,anchor='end') => {
        const node = vector('text',{x:tx,y:ty,'text-anchor':anchor})
        node.textContent = content
        grid.append(node)
      }
      grid.replaceChildren()
      for (let i=0;i<=4;i++) {
        const v = i/5
        text(left-10,y(v)+4,v.toFixed(1))
        grid.append(vector('path',{d:'M'+left+' '+y(v)+'H'+x(limit)}))
      }
      const ticks = width<480?[0,180,365,540,730]:[0,90,180,270,365,455,545,635,730]
      ticks.forEach(d=>text(x(d),height-10,d+' 天',d===limit?'end':'middle'))
      for (const {stability,line,fill} of tracks) {
        let path = ''
        for (let day=0;day<=limit;day+=2)
          path += (day?'L':'M')+x(day).toFixed(2)+' '+y(score(day,stability)).toFixed(2)
        line.setAttribute('d',path)
        fill.setAttribute('d',path+' V'+y(0)+' H'+left+' Z')
      }
      update(+days.value)
    }
    function pause() {
      stop?.()
      running = false
      play.replaceChildren(icon('play'),'播放变化')
    }
    play.onclick = () => {
      if (running) return pause()
      pause()
      const from = +days.value===limit ? 0 : +days.value
      running = true
      play.replaceChildren(icon('pause'),'暂停变化')
      stop = tween((limit-from)*16,t=>update(Math.round(from+(limit-from)*t)),pause)
    }
    days.oninput = () => { pause(); update(+days.value) }
    function scrub(e) {
      pause()
      const pos = e.clientX-graph.getBoundingClientRect().left
      update(Math.round(limit*clamp((pos-left)/(width-left-right),0,1)))
    }
    graph.onpointerdown = e => {
      if (!e.isPrimary || e.button!==0) return
      graph.setPointerCapture(e.pointerId)
      scrub(e)
    }
    graph.onpointermove = e => { if (graph.hasPointerCapture(e.pointerId)) scrub(e) }
    document.addEventListener('visibilitychange', () => { if (document.hidden) pause() })
    const note = el('div','decay-note')
    note.append(icon('time'),el('span','','拖动曲线或滑块查看排序分。相关度 0.8、置信度 0.9 保持不变。'))
    box.append(head,legend,graph,days,presets,note)
    pause()
    update(+days.value)
    fallback.before(box)
    fallback.classList.add('guide-source')
    new ResizeObserver(resize).observe(graph)
  }

  diagram()
  if (guide==='memory') decay()
  if (guide==='memory-lab') {
    grading()
    banks()
  }
})()
