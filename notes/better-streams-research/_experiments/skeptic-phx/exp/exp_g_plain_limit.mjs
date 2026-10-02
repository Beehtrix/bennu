// Experiment G (questions 2 and 6): rows with a plain nested tree leave the
// DOM by a limit, a delete and a reset. What does the client send?
import { runScenario, show } from './harness.mjs';

const rowStatics = ['<li id="', '">', '</li>'];
const nestedStatics = ['<div class="counter"><span class="n">', '</span></div>'];
const row = (id, n) => ({ 0: id, 1: { s: nestedStatics, r: 1, 0: String(n) } });

await runScenario({
  dead: '<ul id="rows" phx-update="stream"></ul>',
  rendered: {
    s: ['<ul id="rows" phx-update="stream">', '</ul>'],
    0: {
      s: rowStatics,
      k: { 0: row('rows-1', 10), 1: row('rows-2', 20), 2: row('rows-3', 30), kc: 3 },
      stream: ['0', [['rows-1', -1, null, null], ['rows-2', -1, null, null], ['rows-3', -1, null, null]], [], true],
    },
  },
  onEvent() { return {}; },
  async steps(api) {
    await api.settle();
    api.push({ 0: { k: { 0: row('rows-4', 40), kc: 1 }, stream: ['0', [['rows-4', -1, -2, null]], []] } });
    await api.settle(300);
    show('ids after an insert with limit -2', await api.page.evaluate(() => [...document.querySelectorAll('#rows > li')].map((e) => e.id)));
    api.push({ 0: { k: { kc: 0 }, stream: ['0', [], ['rows-3']] } });
    await api.settle(300);
    show('ids after a delete of rows-3', await api.page.evaluate(() => [...document.querySelectorAll('#rows > li')].map((e) => e.id)));
    api.push({ 0: { k: { 0: row('rows-9', 90), kc: 1 }, stream: ['0', [['rows-9', -1, null, null]], [], true] } });
    await api.settle(300);
    show('ids after a reset to rows-9', await api.page.evaluate(() => [...document.querySelectorAll('#rows > li')].map((e) => e.id)));
    show('frames the client sent after the join', api.clientFrames((f) => f.event !== 'phx_join').map((f) => [f.event, f.payload]));
    show('page errors', api.pageErrors);
  },
});
