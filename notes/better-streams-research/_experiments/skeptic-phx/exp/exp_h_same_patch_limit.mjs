// Skeptic experiment H: rows with components that one patch inserts and the
// limit trims in the same patch. Question: does the client report the cids?
import { runScenario, show } from './harness.mjs';

const rowStatics = ['<li id="', '">', '</li>'];
const compStatics = ['<div class="counter"><span class="n">', '</span></div>'];

const frames = (api) => api.clientFrames((f) => f.event !== 'phx_join').map((f) => [f.event, f.payload]);
const onEvent = (event, payload) => {
  if (event === 'cids_destroyed') return { cids: payload.cids };
  return {};
};

console.log('\n########## H1: join renders 1 row; a later patch inserts rows 2,3,4,5 with limit -2');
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
    show('frames the client sent', frames(api));
    show('client component cache keys', await api.page.evaluate(() => Object.keys(window.liveSocket.main.rendered.rendered.c)));
    show('page errors', api.pageErrors);
    show('console', api.consoleLog);
  },
});

console.log('\n########## H2: the join itself renders 4 rows with limit -2');
await runScenario({
  dead: '<ul id="rows" phx-update="stream"></ul>',
  rendered: {
    s: ['<ul id="rows" phx-update="stream">', '</ul>'],
    0: {
      s: rowStatics,
      k: {
        0: { 0: 'rows-1', 1: 1 },
        1: { 0: 'rows-2', 1: 2 },
        2: { 0: 'rows-3', 1: 3 },
        3: { 0: 'rows-4', 1: 4 },
        kc: 4,
      },
      stream: ['0', [
        ['rows-1', -1, -2, null],
        ['rows-2', -1, -2, null],
        ['rows-3', -1, -2, null],
        ['rows-4', -1, -2, null],
      ], [], true],
    },
    c: {
      1: { s: compStatics, r: 1, 0: '10' },
      2: { s: 1, r: 1, 0: '20' },
      3: { s: 1, r: 1, 0: '30' },
      4: { s: 1, r: 1, 0: '40' },
    },
  },
  onEvent,
  async steps(api) {
    await api.settle(600);
    show('list after the join', await api.html('#rows'));
    show('frames the client sent', frames(api));
    show('client component cache keys', await api.page.evaluate(() => Object.keys(window.liveSocket.main.rendered.rendered.c)));
    show('page errors', api.pageErrors);
    show('console', api.consoleLog);
  },
});

console.log('\n########## H3: row 1 exists; one patch updates row 1 and inserts rows 2 and 3 with limit -2, so row 1 is trimmed');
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
          0: { 0: 'rows-1', 1: 1 },
          1: { 0: 'rows-2', 1: 2 },
          2: { 0: 'rows-3', 1: 3 },
          kc: 3,
        },
        stream: ['0', [
          ['rows-1', -1, -2, null],
          ['rows-2', -1, -2, null],
          ['rows-3', -1, -2, null],
        ], []],
      },
      c: {
        2: { s: -1, r: 1, 0: '20' },
        3: { s: -1, r: 1, 0: '30' },
      },
    });
    await api.settle(600);
    show('list after the patch', await api.html('#rows'));
    show('frames the client sent', frames(api));
    show('client component cache keys', await api.page.evaluate(() => Object.keys(window.liveSocket.main.rendered.rendered.c)));
    show('page errors', api.pageErrors);
    show('console', api.consoleLog);
  },
});
