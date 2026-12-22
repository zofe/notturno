// The document editor of the panel and of the local kanban (Felice, 22 Dec: as Backlog.md's): TinyMDE (the Markdown
// coloured while you write, its buttons) and three modes, Write / Split / Preview. The preview is Notturno's own, the same
// as the document's page (Mermaid too). Served as immutable: change this file's number when it changes.
// o: {ta: the textarea (sent with the form), pv: the preview, tabs: the buttons (data-tab write|split|preview),
// bar: the buttons' box, pane: the box of text and preview, preview: async text → HTML, draw: el → (Mermaid), dirty: () →}
function mdedit(o) {
  let ed = null, mode = 'write', timer = 0;
  if (window.TinyMDE) {
    ed = new TinyMDE.Editor({textarea: o.ta});
    new TinyMDE.CommandBar({element: o.bar, editor: ed, commands: ['bold', 'italic', 'strikethrough', '|', 'code', '|', 'h1', 'h2', '|', 'ul', 'ol', '|', 'blockquote', 'hr', '|', 'insertLink']});
    o.bar.hidden = false;
    ed.addEventListener('change', () => { o.dirty && o.dirty(); if (mode === 'split') { clearTimeout(timer); timer = setTimeout(show, 350) } });
  } else {
    o.ta.addEventListener('input', () => { o.dirty && o.dirty(); if (mode === 'split') { clearTimeout(timer); timer = setTimeout(show, 350) } });
  }
  const text = () => ed ? ed.getContent() : o.ta.value;
  async function show() { o.pv.innerHTML = await o.preview(text()); o.draw && o.draw(o.pv) }
  function set(m) {
    mode = m;
    o.tabs.forEach(b => b.classList.toggle('on', b.dataset.tab === m));
    o.pane.dataset.mode = m;
    try { localStorage.setItem('mdmode', m) } catch (e) {}
    if (m !== 'write') show();
  }
  o.tabs.forEach(b => b.addEventListener('click', () => set(b.dataset.tab)));
  let first = '';
  try { first = localStorage.getItem('mdmode') || '' } catch (e) {}
  set(['write', 'split', 'preview'].includes(first) ? first : (innerWidth > 900 ? 'split' : 'write'));
}
