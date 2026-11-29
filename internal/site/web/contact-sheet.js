import {byId, button, element} from './dom.js';
import {illustration} from './illustration.js';

const pairPicks = new Set();

function breakdown(photo) {
    const s = photo.score;
    return `Frame ${s.framing} · Light ${s.exposure} · Sharpness ${s.sharpness} · Pose ${s.pose} · Rarity ${s.rarity} · Total ${s.total}`;
}

function inspectable(photo) {
    const details = element('details');
    details.className = 'negative';
    const summary = element('summary', `${photo.appearance.subject.name} · ${photo.appearance.pose} · #${photo.id} · ${photo.score.total}`);
    const body = element('div', breakdown(photo));
    details.append(summary, illustration(photo.appearance), body, element('p', `${photo.location.name}, turn ${photo.turn}`));
    details.open = true;
    return details;
}

function photoCard(photo, act, locked, exhibited) {
    const card = element('article');
    const s = photo.score;
    card.append(illustration(photo.appearance), element('strong', `${photo.appearance.subject.name} · ${s.total}`), element('p', `${photo.appearance.pose} · ${photo.location.name}, turn ${photo.turn}`), element('p', `Frame ${s.framing} · Light ${s.exposure} · Sharpness ${s.sharpness} · Pose ${s.pose} · Rarity ${s.rarity}`), button(exhibited ? 'In exhibition' : 'Exhibit single', () => act({kind:'exhibit', photo:photo.id}), locked || exhibited));
    return card;
}

function workCard(work, photos, act, locked) {
    const card = element('article');
    card.className = `work ${work.kind}`;
    card.append(element('h3', work.kind === 'diptych' ? `Contrast pair · ${work.score}` : `Single · ${work.score}`));
    for (const id of work.photos) {
        const photo = photos.find(item => item.id === id);
        if (photo) card.append(inspectable(photo));
    }
    card.append(button('Remove exhibit', () => act({kind:'unexhibit', photos:work.photos}), locked));
    return card;
}

function pairBuilder(game, act, closed, exhibited) {
    const list = byId('pair-list');
    list.replaceChildren(...game.photos.map(photo => {
        const label = element('label');
        const input = document.createElement('input');
        input.type = 'checkbox';
        input.value = String(photo.id);
        input.checked = pairPicks.has(photo.id);
        input.disabled = closed || exhibited.has(photo.id);
        input.addEventListener('change', () => {
            if (input.checked) pairPicks.add(photo.id); else pairPicks.delete(photo.id);
        });
        label.append(input, ` ${photo.appearance.subject.name} · ${photo.appearance.pose} · #${photo.id} · ${photo.score.total}`);
        return label;
    }));
    byId('make-diptych').disabled = closed || game.works.length >= game.slots;
    byId('make-diptych').onclick = () => {
        const chosen = [...pairPicks];
        if (chosen.length !== 2) { byId('error').textContent = 'Choose exactly two negatives for a contrast pair'; return; }
        act({kind:'diptych', photos:chosen});
    };
}

export function contactSheet(game, act, locked) {
    const closed = locked || Boolean(game.result);
    const exhibited = new Set(game.exhibits || []);
    const known = new Set(game.photos.map(photo => photo.id));
    for (const id of pairPicks) if (!known.has(id)) pairPicks.delete(id);
    byId('slots').textContent = `${game.works.length} of ${game.slots} slots filled`;
    byId('photos').replaceChildren(...game.photos.map(photo => photoCard(photo, act, closed, exhibited.has(photo.id))));
    byId('works').replaceChildren(...game.works.map(work => workCard(work, game.photos, act, closed)));
    pairBuilder(game, act, closed, exhibited);
}

export function clearPairPicks() {
    pairPicks.clear();
}
