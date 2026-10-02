// Experiment D (questions 1, 2 and 4): components in stream rows under a
// limit, a reset, a mixed diff, and a crash answer.
import { runScenario, show } from './harness.mjs';

const rowStatics = ['<li id="', '">', '</li>'];
const compStatics = ['<div class="counter"><span class="n">', '</span></div>'];

const rendered = () => ({
  s: ['<h1>', '</h1><ul id="rows" phx-update="stream">', '</ul>'],
  0: 'title',
  1: {
    s: rowStatics,
    k: { 0: { 0: 'rows-1', 1: 1 }, 1: { 0: 'rows-2', 1: 2 }, 2: { 0: 'rows-3', 1: 3 }, kc: 3 },
    stream: ['0', [['rows-1', -1, null, null], ['rows-2', -1, null, null], ['rows-3', -1, null, null]], [], true],
  },
  c: {
    1: { s: compStatics, r: 1, 0: '10' },
    2: { s: 1, r: 1, 0: '20' },
    3: { s: 1, r: 1, 0: '30' },
  },
});

const frames = (api) => api.clientFrames((f) => f.event !== 'phx_join').map((f) => [f.event, f.payload]);
const mark = (api, id) => api.page.evaluate((id) => {
  const row = document.getElementById(id);
  row.__mark = 'row';
  row.querySelector('.counter').__mark = 'component';
}, id);
const identity = (api, id) => api.page.evaluate((id) => {
  const row = document.getElementById(id);
  return { sameRowNode: row.__mark === 'row', sameComponentNode: row.querySelector('.counter').__mark === 'component' };
}, id);

const base = {
  dead: '<h1>title</h1><ul id="rows" phx-update="stream"></ul>',
  rendered,
  onEvent(event, payload) {
    if (event === 'cids_destroyed') return { cids: payload.cids };
    return {};
  },
};

console.log('\n########## D1: an insert with limit -2 trims the first rows');
await runScenario({
  ...base,
  async steps(api) {
    await api.settle();
    api.push({
      1: { k: { 0: { 0: 'rows-4', 1: 4 }, kc: 1 }, stream: ['0', [['rows-4', -1, -2, null]], []] },
      c: { 4: { s: -1, r: 1, 0: '40' } },   // statics of the component 1 the client already has
    });
    await api.settle(400);
    show('list after the insert', await api.html('#rows'));
    show('frames the client sent', frames(api));
    show('page errors', api.pageErrors);
  },
});

console.log('\n########## D2: a reset keeps row 1 and drops rows 2 and 3; component 1 is not in "c"');
await runScenario({
  ...base,
  async steps(api) {
    await api.settle();
    await mark(api, 'rows-1');
    api.push({
      1: {
        k: { 0: { 0: 'rows-5', 1: 5 }, 1: { 0: 'rows-1', 1: 1 }, kc: 2 },
        stream: ['0', [['rows-5', -1, null, null], ['rows-1', -1, null, null]], [], true],
      },
      c: { 5: { s: -1, r: 1, 0: '50' } },
    });
    await api.settle(400);
    show('list after the reset', await api.html('#rows'));
    show('node identity of row 1', await identity(api, 'rows-1'));
    show('frames the client sent', frames(api));
    show('page errors', api.pageErrors);
  },
});

console.log('\n########## D3: a diff with a view change and a change of component 2, whose row is not sent again');
await runScenario({
  ...base,
  async steps(api) {
    await api.settle();
    api.push({ 0: 'new title', c: { 2: { 0: 'changed' } } });
    await api.settle(400);
    show('h1', await api.html('h1'));
    show('row 2 after the mixed diff', await api.html('#rows-2'));
    show('client cache of component 2', await api.page.evaluate(() => JSON.stringify(window.liveSocket.main.rendered.rendered.c[2])));
    api.push({ c: { 2: { 0: 'changed again' } } });
    await api.settle(400);
    show('row 2 after a component-only diff', await api.html('#rows-2'));
    show('page errors', api.pageErrors);
  },
});

console.log('\n########## D4: a row names cid 9 and "c" has no entry 9');
await runScenario({
  ...base,
  async steps(api) {
    await api.settle();
    api.push({ 1: { k: { 0: { 0: 'rows-9', 1: 9 }, kc: 1 }, stream: ['0', [['rows-9', -1, null, null]], []] } });
    await api.settle(400);
    show('list after the insert', await api.html('#rows'));
    show('page errors', api.pageErrors);
    show('console', api.consoleLog);
  },
});

console.log('\n########## D5: the server answers cids_will_destroy with phx_error, as live-templ2 does today');
await runScenario({
  ...base,
  onEvent(event, payload, { ws, jr, topic }) {
    if (event === 'cids_will_destroy') {
      ws.send(JSON.stringify([jr, null, topic, 'phx_error', {}]));
      return { handled: true };
    }
    return {};
  },
  async steps(api) {
    await api.settle();
    const joinsBefore = api.joins();
    api.push({ 1: { k: { kc: 0 }, stream: ['0', [], ['rows-2']] } });
    await api.settle(3000);
    show('joins', { before: joinsBefore, after: api.joins() });
    show('frames the client sent', api.clientFrames().map((f) => [f.event, f.event === 'phx_join' ? '(join payload)' : f.payload]));
    show('list after the rejoin', await api.html('#rows'));
    show('view classes', await api.page.evaluate(() => document.getElementById('phx-F1').className));
    show('console', api.consoleLog);
    show('page errors', api.pageErrors);
  },
});
