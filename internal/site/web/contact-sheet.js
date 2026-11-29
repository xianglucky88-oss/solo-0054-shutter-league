import {byId, button, element} from './dom.js';
import {illustration} from './illustration.js';

export function contactSheet(game, act, locked) {
    byId('slots').textContent = `${game.exhibits.length} of 3 slots filled`;
    byId('photos').replaceChildren(...game.photos.map(photo => {
        const card = element('article');
        const chosen = game.exhibits.includes(photo.id);
        const s = photo.score;
        card.append(illustration(photo.appearance), element('strong', `${photo.appearance.subject.name} · ${s.total}`), element('p', `${photo.location.name}, turn ${photo.turn}`), element('p', `Frame ${s.framing} · Light ${s.exposure} · Sharpness ${s.sharpness} · Pose ${s.pose} · Rarity ${s.rarity}`), button(chosen ? 'Remove exhibit' : 'Exhibit', () => act({kind: 'exhibit', photo: photo.id}), locked || Boolean(game.result)));
        return card;
    }));
}
