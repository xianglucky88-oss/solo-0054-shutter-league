import {byId, element} from './dom.js';

export function exhibition(game, locked) {
    byId('assignments').replaceChildren(...game.assignments.map(a => element('li', `${a.name} (+${a.bonus}) — ${a.earned ? 'Earned. ' : ''}${a.description}`)));
    byId('submit').disabled = locked || Boolean(game.result) || !game.exhibits.length;
    byId('result').textContent = game.result ? `${game.result.award} · ${game.result.photoPoints} photograph points + ${game.result.bonus} assignment points = ${game.result.total}` : '';
}
