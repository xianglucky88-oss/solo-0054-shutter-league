import {element} from './dom.js';

export function illustration(appearance) {
    const canvas = element('canvas');
    canvas.className = 'subject-preview';
    canvas.width = 180;
    canvas.height = 64;
    canvas.setAttribute('aria-hidden', 'true');
    const context = canvas.getContext('2d');
    const size = 22 - 2 * appearance.distance;
    context.translate(90, 32);
    context.fillStyle = appearance.subject.color;
    context.beginPath();
    context.ellipse(-4, 7, size * 1.8, size * .6, -.1, 0, Math.PI * 2);
    context.ellipse(size, 1, size * .48, size * .45, 0, 0, Math.PI * 2);
    context.fill();
    return canvas;
}
