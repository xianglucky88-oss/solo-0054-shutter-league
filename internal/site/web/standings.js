import {byId, button, element} from './dom.js';
import {illustration} from './illustration.js';

function receiptDetails(receipt) {
    const box = element('div', undefined);
    box.className = 'receipt';
    box.append(element('h3', `${receipt.heat.replace('heat-', 'Heat ')} · ${receipt.result.award}`));
    const photos = element('ol');
    photos.className = 'receipt-photos';
    for (const photo of receipt.exhibits) {
        const item = element('li');
        item.append(illustration(photo.appearance), element('strong', `${photo.appearance.subject.name} · ${photo.score.total}`));
        item.append(element('p', `${photo.location.name}, turn ${photo.turn}`));
        photos.append(item);
    }
    box.append(photos);
    const earned = receipt.assignments.filter(a => a.earned);
    if (earned.length) {
        box.append(element('p', `Assignment bonuses: ${earned.map(a => `${a.name} (+${a.bonus})`).join(', ')}`));
    } else {
        box.append(element('p', 'No assignment bonuses.'));
    }
    box.append(element('p', `Award basis: ${receipt.result.award} — ${receipt.result.photoPoints} photograph points + ${receipt.result.bonus} assignment points = ${receipt.result.total}.`));
    return box;
}

export function standings(game) {
    const list = byId('standings');
    const history = byId('history');
    if (!game.standings.length) {
        list.replaceChildren(element('li', 'No official results yet.'));
        history.replaceChildren();
        return;
    }
    list.replaceChildren(...game.standings.map(standing => {
        const item = element('li', undefined);
        const label = element('button', `#${standing.rank} · ${standing.receipt.heat.replace('heat-', 'Heat ')} · ${standing.receipt.result.total} pts · ${standing.receipt.result.award}`);
        label.addEventListener('click', () => {
            history.replaceChildren(receiptDetails(standing.receipt));
            history.scrollIntoView({behavior: 'smooth', block: 'nearest'});
        });
        item.append(label);
        return item;
    }));
}

export function receipt(game) {
    const target = byId('result');
    if (!game.receipt) {
        target.textContent = game.result ? `${game.result.award} · ${game.result.photoPoints} photograph points + ${game.result.bonus} assignment points = ${game.result.total}` : '';
        return;
    }
    const r = game.receipt.result;
    target.textContent = `${game.receipt.heat.replace('heat-', 'Heat ')} official: ${r.award} · ${r.photoPoints} photograph points + ${r.bonus} assignment points = ${r.total}`;
}
