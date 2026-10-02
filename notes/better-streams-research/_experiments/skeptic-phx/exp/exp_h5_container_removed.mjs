// Skeptic experiment H5: a patch removes the whole stream container, with no
// stream operation at all. Do the rows leave, and does the client report the
// components?
import { runScenario, show } from './harness.mjs';

const rowStatics = ['<li id="', '">', '</li>'];
const compStatics = ['<div class="counter"><span class="n">', '</span></div>'];

const frames = (api) => api.clientFrames((f) => f.event !== 'phx_join').map((f) => [f.event, f.payload]);

await runScenario({
  dead: '<main id="m"></main>',
  rendered: {
    s: ['<main id="m">', '</main>'],
    0: {
      s: ['<ul id="rows" phx-update="stream">', '</ul>'],
      0: {
        s: rowStatics,
        k: { 0: { 0: 'rows-1', 1: 1 }, 1: { 0: 'rows-2', 1: 2 }, kc: 2 },
        stream: ['0', [['rows-1', -1, null, null], ['rows-2', -1, null, null]], [], true],
      },
    },
    c: {
      1: { s: compStatics, r: 1, 0: '10' },
      2: { s: 1, r: 1, 0: '20' },
    },
  },
  onEvent(event, payload) {
    if (event === 'cids_destroyed') return { cids: payload.cids };
    return {};
  },
  async steps(api) {
    await api.settle();
    show('page after join', await api.html('#m'));
    api.push({ 0: { s: ['<p id="gone">no list</p>'] } });
    await api.settle(600);
    show('page after the patch', await api.html('#m'));
    show('frames the client sent', frames(api));
    show('page errors', api.pageErrors);
    show('console', api.consoleLog);
  },
});
