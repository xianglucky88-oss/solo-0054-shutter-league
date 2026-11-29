import {byId, element} from './dom.js';
import {receipt} from './standings.js';

export function exhibition(game, locked) {
    byId('assignments').replaceChildren(...game.assignments.map(a => element('li', `${a.name} (+${a.bonus}) — ${a.earned ? 'Earned. ' : ''}${a.description}`)));
    byId('submit').disabled = locked || Boolean(game.result) || !game.exhibits.length;
    byId('confirm-note').textContent = '';
    receipt(game);
}
