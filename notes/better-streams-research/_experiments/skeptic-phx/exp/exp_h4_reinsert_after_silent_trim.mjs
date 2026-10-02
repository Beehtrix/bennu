// Skeptic experiment H4: a row with a component was trimmed by the limit in
// the patch that inserted it, so the client reported nothing (see H1). The
// server still has the component. It inserts the row again, and the
// component did not change, so the diff has the cid in the row and no entry
// under "c". This is what Phoenix's Diff sends for an unchanged component
// (diff.ex render_component: no entry in cdiffs when the diff is empty and
// the component is not new).
import { runScenario, show } from './harness.mjs';

const rowStatics = ['<li id="', '">', '</li>'];
const compStatics = ['<div class="counter"><span class="n">', '</span></div>'];

const frames = (api) => api.clientFrames((f) => f.event !== 'phx_join').map((f) => [f.event, f.payload]);
const onEvent = (event, payload) => {
  if (event === 'cids_destroyed') return { cids: payload.cids };
  return {};
};

await runScenario({
  dead: '<ul id="rows" phx-update="stream"></ul>',
  rendered: {
    s: ['<ul id="rows" phx-update="stream">', '</ul>'],
    0: {
      s: rowStatics,
      k: { 0: { 0: 'rows-1', 1: 1 }, kc: 1 },
      stream: ['0', [['rows-1', -1, null, null]], [], true],
    },
    c: { 1: { s: compStatics, r: 1, 0: '10' } },
  },
  onEvent,
  async steps(api) {
    await api.settle();
    api.push({
      0: {
        k: {
          0: { 0: 'rows-2', 1: 2 },
          1: { 0: 'rows-3', 1: 3 },
          2: { 0: 'rows-4', 1: 4 },
          3: { 0: 'rows-5', 1: 5 },
          kc: 4,
        },
        stream: ['0', [
          ['rows-2', -1, -2, null],
          ['rows-3', -1, -2, null],
          ['rows-4', -1, -2, null],
          ['rows-5', -1, -2, null],
        ], []],
      },
      c: {
        2: { s: -1, r: 1, 0: '20' },
        3: { s: -1, r: 1, 0: '30' },
        4: { s: -1, r: 1, 0: '40' },
        5: { s: -1, r: 1, 0: '50' },
      },
    });
    await api.settle(600);
    show('list after the bulk insert', await api.html('#rows'));
    show('frames the client sent so far', frames(api));

    // the server inserts row 2 again; component 2 did not change
    api.push({
      0: {
        k: { 0: { 0: 'rows-2', 1: 2 }, kc: 1 },
        stream: ['0', [['rows-2', -1, null, null]], []],
      },
    });
    await api.settle(600);
    show('list after row 2 came back with an unchanged component', await api.html('#rows'));
    show('frames the client sent', frames(api));
    show('page errors', api.pageErrors);
    show('console', api.consoleLog);
  },
});
