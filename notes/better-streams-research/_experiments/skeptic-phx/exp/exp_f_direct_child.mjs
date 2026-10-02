// Experiment F (question 1): the component's root element is the stream row
// itself, as in Phoenix's own fixture StreamResetLCLive.
import { runScenario, show } from './harness.mjs';

const compStatics = ['<li id="', '"><span class="n">', '</span><button phx-click="inc" phx-target="', '">inc</button></li>'];
const frames = (api) => api.clientFrames((f) => f.event !== 'phx_join').map((f) => [f.event, f.payload]);

await runScenario({
  dead: '<ul id="rows" phx-update="stream"></ul>',
  rendered: {
    s: ['<ul id="rows" phx-update="stream">', '</ul>'],
    0: {
      s: ['', ''],
      k: { 0: { 0: 1 }, 1: { 0: 2 }, 2: { 0: 3 }, kc: 3 },
      stream: ['0', [['rows-1', -1, null, null], ['rows-2', -1, null, null], ['rows-3', -1, null, null]], [], true],
    },
    c: {
      1: { s: compStatics, r: 1, 0: 'rows-1', 1: '10', 2: '1' },
      2: { s: 1, r: 1, 0: 'rows-2', 1: '20', 2: '2' },
      3: { s: 1, r: 1, 0: 'rows-3', 1: '30', 2: '3' },
    },
  },
  onEvent(event, payload) {
    if (event === 'cids_destroyed') return { cids: payload.cids };
    if (event === 'event' && payload.cid !== undefined) return { diff: { c: { [payload.cid]: { 1: 'bumped' } } } };
    return {};
  },
  async steps(api) {
    await api.settle();
    show('list after join', await api.html('#rows'));
    await api.page.click('#rows-1 button');
    await api.settle();
    await api.page.evaluate(() => { document.getElementById('rows-1').__mark = 'row'; });
    // reset: rows 4, 1; component 1 unchanged and absent from "c"
    api.push({
      0: {
        k: { 0: { 0: 4 }, 1: { 0: 1 }, kc: 2 },
        stream: ['0', [['rows-4', -1, null, null], ['rows-1', -1, null, null]], [], true],
      },
      c: { 4: { s: -1, r: 1, 0: 'rows-4', 1: '40', 2: '4' } },
    });
    await api.settle(400);
    show('list after the reset', await api.html('#rows'));
    show('row 1 is the same node', await api.page.evaluate(() => document.getElementById('rows-1').__mark === 'row'));
    show('frames the client sent', frames(api));
    show('page errors', api.pageErrors);
    show('console', api.consoleLog);
  },
});
