// Effects for resources/views/landing.html. The page is complete without this
// file, so nothing here may be needed to read it or to reach the login page.
const reducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)');
const finePointer = window.matchMedia('(hover: hover) and (pointer: fine)');

// Checked on every event, so a changed system setting applies without a reload.
// pointerType also covers touch screens on devices that have a mouse as well.
function allowsPointerEffects(event: PointerEvent): boolean {
    return event.pointerType === 'mouse' && finePointer.matches && !reducedMotion.matches;
}

/** Pointer position inside the element, from 0 to 1 on each axis. */
function position(element: HTMLElement, event: PointerEvent): { x: number; y: number } {
    const box = element.getBoundingClientRect();
    return { x: (event.clientX - box.left) / box.width, y: (event.clientY - box.top) / box.height };
}

function follow(selector: string, move: (element: HTMLElement, event: PointerEvent) => void, reset: string[]): void {
    for (const element of document.querySelectorAll<HTMLElement>(selector)) {
        element.addEventListener('pointermove', (event) => {
            if (allowsPointerEffects(event)) {
                move(element, event);
            }
        });
        element.addEventListener('pointerleave', () => {
            delete element.dataset.active;
            for (const property of reset) {
                element.style.removeProperty(property);
            }
        });
    }
}

follow(
    '[data-spotlight]',
    (element, event) => {
        const { x, y } = position(element, event);
        element.style.setProperty('--spot-x', `${x * 100}%`);
        element.style.setProperty('--spot-y', `${y * 100}%`);
        element.dataset.active = '';
    },
    ['--spot-x', '--spot-y'],
);

follow(
    '[data-tilt]',
    (element, event) => {
        const { x, y } = position(element, event);
        const degrees = 4;
        element.style.setProperty('--tilt-x', `${(0.5 - y) * degrees}deg`);
        element.style.setProperty('--tilt-y', `${(x - 0.5) * degrees}deg`);
    },
    ['--tilt-x', '--tilt-y'],
);

follow(
    '[data-magnetic]',
    (element, event) => {
        const { x, y } = position(element, event);
        const reach = 8;
        element.style.setProperty('--magnet-x', `${(x - 0.5) * reach}px`);
        element.style.setProperty('--magnet-y', `${(y - 0.5) * reach}px`);
    },
    ['--magnet-x', '--magnet-y'],
);

// Scroll reveal hides only what the observer reports as still below the screen,
// so a browser without it, or a failed script, shows everything.
if ('IntersectionObserver' in window && !reducedMotion.matches) {
    const observer = new IntersectionObserver((entries) => {
        for (const entry of entries) {
            if (entry.isIntersecting) {
                entry.target.classList.remove('reveal-pending');
                observer.unobserve(entry.target);
            } else if (entry.boundingClientRect.top >= window.innerHeight) {
                entry.target.classList.add('reveal-pending');
            }
        }
    });
    for (const element of document.querySelectorAll('[data-reveal]')) {
        observer.observe(element);
    }
}

const menu = document.querySelector<HTMLDetailsElement>('[data-menu]');
if (menu) {
    menu.addEventListener('click', (event) => {
        if (event.target instanceof Element && event.target.closest('a')) {
            menu.open = false;
        }
    });
    document.addEventListener('click', (event) => {
        if (event.target instanceof Node && !menu.contains(event.target)) {
            menu.open = false;
        }
    });
    document.addEventListener('keydown', (event) => {
        if (event.key === 'Escape' && menu.open) {
            menu.open = false;
            menu.querySelector('summary')?.focus();
        }
    });
}

const backToTop = document.querySelector<HTMLElement>('[data-back-to-top]');
if (backToTop) {
    const update = () => backToTop.toggleAttribute('data-hidden', window.scrollY < 600);
    window.addEventListener('scroll', update, { passive: true });
    update();
}
