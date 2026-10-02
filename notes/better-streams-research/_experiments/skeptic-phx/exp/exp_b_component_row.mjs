// Experiment B (questions 1 to 4): a Phoenix component, carried under "c" and
// referenced by a numeric cid, inside a stream row.
import { runScenario, show } from './harness.mjs';

// the row's markup: a <li id> with one dynamic, the component
const rowStatics = ['<li id="', '">', '</li>'];
// the component's markup: single root, one button with phx-target and one without
const compStatics = [
  '<div class="counter"><span class="n">',
  '</span><button class="targeted" phx-click="inc" phx-target="',
  '" phx-value-by="2">inc</button><button class="untargeted" phx-click="inc">inc</button></div>',
];

const rendered = {
  s: ['<ul id="rows" phx-update="stream">', '</ul><button id="del" phx-click="del">del</button>'],
  0: {
    s: rowStatics,
    k: {
      0: { 0: 'rows-1', 1: 1 },
      1: { 0: 'rows-2', 1: 2 },
      2: { 0: 'rows-3', 1: 3 },
      kc: 3,
    },
    stream: ['0', [['rows-1', -1, null, null], ['rows-2', -1, null, null], ['rows-3', -1, null, null]], [], true],
  },
  c: {
    1: { s: compStatics, r: 1, 0: '10', 1: '1' },
    2: { s: 1, r: 1, 0: '20', 1: '2' },   // shares component 1's statics
    3: { s: 1, r: 1, 0: '30', 1: '3' },
  },
};

const mode = process.argv[2] || 'ok';

await runScenario({
  name: 'component row',
  dead: '<ul id="rows" phx-update="stream"></ul>',
  rendered,
  onEvent(event, payload, { reply }) {
    if (event === 'event' && payload.event === 'inc' && payload.cid !== undefined) {
      // a component-only diff, as a component's own event produces
      return { diff: { c: { [payload.cid]: { 0: 'bumped' } } } };
    }
    if (event === 'cids_will_destroy') {
      if (mode === 'error') { reply({ reason: 'unknown event' }, 'error'); return { handled: true }; }
      if (mode === 'silent') return { noReply: true };
      if (mode === 'okempty') return {};
      return {};
    }
    if (event === 'cids_destroyed') {
      if (mode === 'okempty') return {};          // an ok reply without "cids"
      return { cids: payload.cids };
    }
    return {};
  },
  async steps(api) {
    await api.settle();
    show('DOM after join', await api.html('#rows'));

    await api.page.click('#rows-1 button.targeted');
    await api.settle();
    await api.page.click('#rows-1 button.untargeted');
    await api.settle();
    show('DOM of row 1 after the component-only diff', await api.html('#rows-1'));

    // delete row 2 by a server push
    api.push({ 0: { k: { kc: 0 }, stream: ['0', [], ['rows-2']] } });
    await api.settle(400);
    show('DOM after delete of rows-2', await api.html('#rows'));

    show('frames the client sent (without heartbeats and join)',
      api.clientFrames((f) => f.event !== 'phx_join'));
    show('client component cache keys', await api.page.evaluate(() => Object.keys(window.liveSocket.main.rendered.rendered.c)));
    show('diagnostics', await api.diagnostics());
    show('page errors', api.pageErrors);
    show('console', api.consoleLog);
  },
});
