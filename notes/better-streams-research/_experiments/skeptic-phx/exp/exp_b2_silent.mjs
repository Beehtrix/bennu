// Experiment B2 (question 2): the server never answers cids_will_destroy.
import { runScenario, show } from './harness.mjs';

const rowStatics = ['<li id="', '">', '</li>'];
const compStatics = ['<div class="counter"><span class="n">', '</span></div>'];

const rendered = {
  s: ['<ul id="rows" phx-update="stream">', '</ul>'],
  0: {
    s: rowStatics,
    k: { 0: { 0: 'rows-1', 1: 1 }, 1: { 0: 'rows-2', 1: 2 }, kc: 2 },
    stream: ['0', [['rows-1', -1, null, null], ['rows-2', -1, null, null]], [], true],
  },
  c: { 1: { s: compStatics, r: 1, 0: '10' }, 2: { s: 1, r: 1, 0: '20' } },
};

await runScenario({
  name: 'silent server',
  dead: '<ul id="rows" phx-update="stream"></ul>',
  rendered,
  onEvent(event) {
    if (event === 'cids_will_destroy') return { noReply: true };
    return {};
  },
  async steps(api) {
    await api.settle();
    const t0 = Date.now();
    const navBefore = api.navigations();
    api.push({ 0: { k: { kc: 0 }, stream: ['0', [], ['rows-2']] } });
    await api.settle(500);
    show('frames right after the delete', api.clientFrames((f) => f.event !== 'phx_join').map((f) => [f.event, f.payload]));
    // PUSH_TIMEOUT is 30 s; the reload follows 5 to 10 s later
    let reloadedAt = null;
    while (Date.now() - t0 < 50000) {
      await api.settle(1000);
      if (api.navigations() > navBefore) { reloadedAt = Date.now() - t0; break; }
    }
    show('page navigations after the delete', { before: navBefore, after: api.navigations(), reloadedAfterMs: reloadedAt });
    show('joins seen by the fake server', api.joins());
    show('console', api.consoleLog);
    show('page errors', api.pageErrors);
  },
});
