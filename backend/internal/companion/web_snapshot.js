(engine) => {
  // 在目标页面内采集摘要。搜索结果按引擎的页面结构提取，普通网页走通用内容提取流程。
  const snapshot = {url: location.href, title: document.title.slice(0, 240)};
  if (engine) {
    const selectors = {
      bing: '#b_results .b_algo, li.b_algo',
      so360: 'li.res-list, .result .res-list',
      baidu: '#content_left .result, #content_left .c-container',
      duckduckgo: '.results .result, [data-testid="result"]'
    };
    const matches = document.querySelectorAll(selectors[engine]);
    snapshot.results = [];
    for (const item of matches) {
      const anchor = item.querySelector('h2 a[href],h3 a[href],a.result__a,a[data-testid=result-title-a]');
      if (!anchor || !anchor.textContent.trim() || /^\d+$/.test(anchor.textContent.trim()) || item.matches('.result--ad,.ec-tuiguang')) continue;
      const snippet = item.querySelector('.b_caption p,.result__snippet,.c-abstract,[class*=content-right],p');
      const published = item.querySelector('time[datetime]')?.dateTime ||
        (item.querySelector('time,.date,.news_dt,.c-color-gray2,.b_secondaryText,.result__timestamp')?.textContent.match(/\b(20\d\d)[年.\/-](\d{1,2})[月.\/-](\d{1,2})日?/) || []).slice(1).map(x=>x.padStart(2,'0')).join('-');
      snapshot.results.push({
        title: anchor.textContent.trim().slice(0,200),
        url: (item.getAttribute('mu') || anchor.href).slice(0,4096),
        snippet: (snippet?.innerText.trim() || snippet?.textContent.trim() || item.innerText.trim()).slice(0,1400),
        published_date: published
      });
      if (snapshot.results.length === 24) break;
    }
  } else {
    const main = document.querySelector('article,main,[role=main]') || document.body;
    snapshot.text = (main?.innerText || '').trim().slice(0,9000);
    snapshot.links = Array.from(main?.querySelectorAll('a[href]') || []).slice(0,12)
      .map(a=>({title:a.innerText.trim().slice(0,100),url:a.href.slice(0,500)}));
  }
  return snapshot;
}
