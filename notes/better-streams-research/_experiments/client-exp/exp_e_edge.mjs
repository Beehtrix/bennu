// Experiment E: edge cases around the component marker.
import { runScenario, show, VIEW_ID } from './harness.mjs';

const frames = (api) => api.clientFrames((f) => f.event !== 'phx_join').map((f) => [f.event, f.payload]);

console.log('\n########## E1: a component under "c" without "r":1');
await runScenario({
  dead: '<ul id="rows" phx-update="stream"></ul>',
  rendered: {
    s: ['<ul id="rows" phx-update="stream">', '</ul>'],
    0: {
      s: ['<li id="', '">', '</li>'],
      k: { 0: { 0: 'rows-1', 1: 1 }, kc: 1 },
      stream: ['0', [['rows-1', -1, null, null]], [], true],
    },
    c: { 1: { s: ['<div class="counter"><span class="n">', '</span><button phx-click="inc" phx-target="1">inc</button></div>'], 0: '10' } },
  },
  onEvent(event, payload) {
    if (event === 'cids_destroyed') return { cids: payload.cids };
    return {};
  },
  async steps(api) {
    await api.settle();
    show('row 1 after join', await api.html('#rows-1'));
    await api.page.click('#rows-1 button');
    await api.settle();
    api.push({ c: { 1: { 0: 'changed' } } });
    await api.settle(300);
    show('row 1 after a component-only diff', await api.html('#rows-1'));
    api.push({ 0: { k: { kc: 0 }, stream: ['0', [], ['rows-1']] } });
    await api.settle(300);
    show('frames the client sent', frames(api));
    show('console', api.consoleLog);
    show('page errors', api.pageErrors);
  },
});

console.log('\n########## E2: a plain nested tree whose markup carries data-phx-component itself, no "c" key');
await runScenario({
  dead: '<ul id="rows" phx-update="stream"></ul>',
  rendered: {
    s: ['<ul id="rows" phx-update="stream">', '</ul>'],
    0: {
      s: ['', ''],
      k: {
        0: { 0: { s: ['<li id="', '"><div data-phx-component="', `" data-phx-view="${VIEW_ID}" class="counter"><span class="n">`, '</span><button phx-click="Rows/counter:Inc" phx-value-key="', '">inc</button></div></li>'], r: 1, 0: 'rows-1', 1: '7', 2: '10', 3: 'rows-1' } },
        kc: 1,
      },
      stream: ['0', [['rows-1', -1, null, null]], [], true],
    },
  },
  onEvent(event, payload) {
    if (event === 'cids_destroyed') return { cids: payload.cids };
    return {};
  },
  async steps(api) {
    await api.settle();
    show('row 1 after join', await api.html('#rows-1'));
    await api.page.click('#rows-1 button');
    await api.settle();
    api.push({ 0: { k: { kc: 0 }, stream: ['0', [], ['rows-1']] } });
    await api.settle(300);
    show('frames the client sent', frames(api));
    show('console', api.consoleLog);
    show('page errors', api.pageErrors);
  },
});

console.log('\n########## E3: a view button in a row, next to a component in the same row');
await runScenario({
  dead: '<ul id="rows" phx-update="stream"></ul>',
  rendered: {
    s: ['<ul id="rows" phx-update="stream">', '</ul>'],
    0: {
      s: ['<li id="', '">', '<button class="remove" phx-click="users:Remove" phx-value-id="', '">remove</button></li>'],
      k: { 0: { 0: 'rows-1', 1: 1, 2: '1' }, kc: 1 },
      stream: ['0', [['rows-1', -1, null, null]], [], true],
    },
    c: { 1: { s: ['<div class="counter"><button class="inside" phx-click="users:Remove" phx-value-id="', '">remove from inside</button></div>'], r: 1, 0: '1' } },
  },
  onEvent(event, payload) {
    if (event === 'cids_destroyed') return { cids: payload.cids };
    return {};
  },
  async steps(api) {
    await api.settle();
    await api.page.click('#rows-1 button.inside');
    await api.settle();
    await api.page.click('#rows-1 button.remove');
    await api.settle();
    show('frames the client sent', frames(api));
    show('page errors', api.pageErrors);
  },
});
