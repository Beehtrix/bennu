// Experiment A (question 5): a stream row that belongs to the view, with
// phx-click and phx-value-* on a button. No component anywhere.
import { runScenario, show } from './harness.mjs';

const rowStatics = ['<tr id="', '"><td class="name">', '</td><td><button class="toggle" phx-click="users:Toggle" phx-value-id="', '">toggle</button><a class="link" href="#" phx-click="users:Remove" phx-value-id="', '" phx-value-extra="x">remove</a></td></tr>'];

const rendered = {
  s: ['<table><tbody id="users" phx-update="stream">', '</tbody></table>'],
  0: {
    s: ['', ''],
    k: {
      0: { 0: { s: rowStatics, r: 1, 0: 'users-1', 1: 'ada', 2: '1', 3: '1' } },
      1: { 0: { s: rowStatics, r: 1, 0: 'users-2', 1: 'grace', 2: '2', 3: '2' } },
      kc: 2,
    },
    stream: ['0', [['users-1', -1, null, null], ['users-2', -1, null, null]], [], true],
  },
};

await runScenario({
  name: 'plain row',
  dead: '<table><tbody id="users" phx-update="stream"><tr id="users-1"><td>dead</td></tr></tbody></table>',
  rendered,
  onEvent(event, payload) {
    if (event === 'event' && payload.event === 'users:Remove') {
      return { diff: { 0: { k: { kc: 0 }, stream: ['0', [], ['users-' + payload.value.id]] } } };
    }
    return {};
  },
  async steps(api) {
    await api.settle();
    show('DOM after join', await api.html('#users'));
    await api.page.click('#users-1 button.toggle');
    await api.settle();
    await api.page.click('#users-2 a.link');
    await api.settle();
    show('frames the client sent (without heartbeats)', api.clientFrames());
    show('DOM after remove of users-2', await api.html('#users'));
    show('diagnostics', await api.diagnostics());
    show('page errors', api.pageErrors);
  },
});
