import {byId, button, element} from './dom.js';
import {readCamera} from './camera.js';
import {framedFor} from './illustration.js';

export function field(game, act, locked) {
    const closed = locked || Boolean(game.result) || game.turn >= game.turns;
    const lensId = readCamera().lens;
    const lens = game.lenses.find(item => item.id === lensId) || game.lenses[0];
    byId('status').textContent = `Turn ${game.turn}/${game.turns}  ·  ${game.frames} exposures  ·  ${game.weather.name}  ·  Light ${game.light}`;
    byId('location').textContent = game.place.name;
    byId('wait').disabled = closed;
    byId('places').replaceChildren(...game.locations.map(place => button(place.name, () => act({kind:'move', target:place.id}), closed || game.place.id === place.id)));
    byId('subjects').replaceChildren(...game.subjects.map(scene => {
        const card = element('article');
        const visibility = scene.visibilities[lens.id] || {ratio: 0, visiblePixels: 0, outlinePixels: 0};
        const percent = Math.round(visibility.ratio * 1000) / 10;
        const preview = framedFor(scene, lens.viewport);
        preview.title = `${visibility.visiblePixels} of ${visibility.outlinePixels} outline pixels visible`;
        card.append(preview, element('strong', scene.subject.name), element('p', `${scene.pose} · Distance ${scene.distance} · Motion ${scene.subject.motion}`), element('p', `${lens.name} · Visible ${percent}%`), button('Take photo', () => act({kind:'shoot', target:scene.subject.id, camera:readCamera()}), closed || !game.frames));
        return card;
    }));
    if (!game.subjects.length) byId('subjects').textContent = game.result || game.turn >= game.turns ? 'Field session ended.' : 'No subjects in sight.';
}
