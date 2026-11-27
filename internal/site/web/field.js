import {byId, button, element} from './dom.js';
import {readCamera} from './camera.js';
import {illustration} from './illustration.js';

export function field(game, act, locked) {
    const closed = locked || Boolean(game.result) || game.turn >= game.turns;
    byId('status').textContent = `Turn ${game.turn}/${game.turns}  ·  ${game.frames} exposures  ·  ${game.weather.name}  ·  Light ${game.light}`;
    byId('location').textContent = game.place.name;
    byId('wait').disabled = closed;
    byId('places').replaceChildren(...game.locations.map(place => button(place.name, () => act({kind:'move', target:place.id}), closed || game.place.id === place.id)));
    byId('subjects').replaceChildren(...game.encounters.map(appearance => {
        const card = element('article');
        card.append(illustration(appearance), element('strong', appearance.subject.name), element('p', `${appearance.pose} · Distance ${appearance.distance} · Motion ${appearance.subject.motion}`), button('Take photo', () => act({kind:'shoot', target:appearance.subject.id, camera:readCamera()}), closed || !game.frames));
        return card;
    }));
    if (!game.encounters.length) byId('subjects').textContent = game.result || game.turn >= game.turns ? 'Field session ended.' : 'No subjects in sight.';
}
