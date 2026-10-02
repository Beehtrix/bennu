// Experiment C (question 6): a plain nested rendered tree, with its own
// statics, inside a stream row. No "c" key, no cid.
// Variants: the nested root with or without "r":1, with or without a DOM id,
// statics inline or through the root "p" table.
import { runScenario, show } from './harness.mjs';

function build(variant) {
  const rowStatics = ['<li id="', '"><span class="name">', '</span>', '</li>'];
  const nestedStatics = variant.nestedId
    ? ['<div id="', '-counter" class="counter"><span class="n">', '</span><button phx-click="', '" phx-value-key="', '">inc</button><input class="note"></div>']
    : ['<div class="counter" data-row="', '"><span class="n">', '</span><button phx-click="', '" phx-value-key="', '">inc</button><input class="note"></div>'];

  const templates = {};
  const statics = (s, index) => {
    if (!variant.templates) return s;
    templates[index] = s;
    return index;
  };

  const nested = (id, n) => {
    const t = { s: statics(nestedStatics, 1), 0: id, 1: String(n), 2: 'Rows/counter:Inc', 3: id };
    if (variant.nestedRoot) t.r = 1;
    return t;
  };
  const row = (id, name, n) => ({
    0: { s: statics(rowStatics, 0), r: 1, 0: id, 1: name, 2: nested(id, n) },
  });
  const withTemplates = (payload) => {
    if (variant.templates) payload.p = { ...templates };
    return payload;
  };

  const rendered = withTemplates({
    s: ['<ul id="rows" phx-update="stream">', '</ul>'],
    0: {
      s: ['', ''],
      k: { 0: row('rows-1', 'ada', 10), 1: row('rows-2', 'grace', 20), 2: row('rows-3', 'linus', 30), kc: 3 },
      stream: ['0', [['rows-1', -1, null, null], ['rows-2', -1, null, null], ['rows-3', -1, null, null]], [], true],
    },
  });
  const update = (id, name, n, opts = {}) => withTemplates({
    0: {
      k: { 0: row(id, name, n), kc: 1 },
      stream: ['0', [[id, opts.at ?? -1, opts.limit ?? null, opts.updateOnly ?? null]], []],
    },
  });
  const reset = (rows) => {
    const k = { kc: rows.length };
    rows.forEach(([id, name, n], i) => { k[i] = row(id, name, n); });
    return withTemplates({
      0: { k, stream: ['0', rows.map(([id]) => [id, -1, null, null]), [], true] },
    });
  };
  return { rendered, update, reset };
}

const variants = [
  { label: 'nested tree with r:1, root without id, inline statics', nestedRoot: true, nestedId: false, templates: false },
  { label: 'nested tree without r, root without id, inline statics', nestedRoot: false, nestedId: false, templates: false },
  { label: 'nested tree with r:1, root with id, inline statics', nestedRoot: true, nestedId: true, templates: false },
  { label: 'nested tree with r:1, root without id, statics in root "p"', nestedRoot: true, nestedId: false, templates: true },
];

for (const variant of variants) {
  const { rendered, update, reset } = build(variant);
  console.log('\n\n##################################################');
  console.log('VARIANT: ' + variant.label);
  await runScenario({
    name: variant.label,
    dead: '<ul id="rows" phx-update="stream"></ul>',
    rendered,
    onEvent() { return {}; },
    async steps(api) {
      await api.settle();
      show('row 1 after join', await api.html('#rows-1'));

      // mark the nodes and type into the input of row 1
      await api.page.evaluate(() => {
        const row = document.getElementById('rows-1');
        row.__mark = 'row';
        row.querySelector('.counter').__mark = 'nested';
        row.querySelector('input.note').__mark = 'input';
      });
      await api.page.fill('#rows-1 input.note', 'typed text');
      await api.page.evaluate(() => document.activeElement && document.activeElement.blur());

      // the server updates row 1: an insert of a known id, sent whole
      api.push(update('rows-1', 'ada', 11, { updateOnly: true }));
      await api.settle(300);
      show('row 1 after an update-only insert', await api.html('#rows-1'));
      show('node identity after the update', await api.page.evaluate(() => {
        const row = document.getElementById('rows-1');
        const nested = row.querySelector('.counter');
        const input = row.querySelector('input.note');
        return {
          sameRowNode: row.__mark === 'row',
          sameNestedRootNode: nested.__mark === 'nested',
          sameInputNode: input.__mark === 'input',
          inputValue: input.value,
        };
      }));

      // click inside the nested tree
      await api.page.click('#rows-1 .counter button');
      await api.settle();

      // a reset that inserts row 1 again and drops rows 2 and 3
      await api.page.evaluate(() => {
        const row = document.getElementById('rows-1');
        row.__mark = 'row';
        row.querySelector('.counter').__mark = 'nested';
      });
      api.push(reset([['rows-4', 'zed', 40], ['rows-1', 'ada', 12]]));
      await api.settle(300);
      show('list after a reset with rows 4 and 1', await api.html('#rows'));
      show('node identity after the reset', await api.page.evaluate(() => {
        const row = document.getElementById('rows-1');
        const nested = row.querySelector('.counter');
        return { sameRowNode: row.__mark === 'row', sameNestedRootNode: nested.__mark === 'nested' };
      }));

      show('frames the client sent (without heartbeats and join)',
        api.clientFrames((f) => f.event !== 'phx_join').map((f) => [f.event, f.payload]));
      show('client cache of the stream after the renders',
        await api.page.evaluate(() => JSON.stringify(window.liveSocket.main.rendered.rendered[0])));
      show('diagnostics', await api.diagnostics());
      show('page errors', api.pageErrors);
      show('console', api.consoleLog);
    },
  });
}
