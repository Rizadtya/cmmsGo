import type { Location, LocationType } from '@/types';

export interface LocationNode {
    location: Location;
    depth: number;
}

/**
 * Flattens the server's code-ordered list into depth-first tree order. Locations whose parent is
 * missing are treated as roots, and a parent chain that loops is cut so every location appears once.
 */
export function flattenLocationTree(locations: Location[]): LocationNode[] {
    const ids = new Set(locations.map((location) => location.id));
    const children = new Map<number | null, Location[]>();
    for (const location of locations) {
        const parent = location.parent_id !== null && ids.has(location.parent_id) ? location.parent_id : null;
        children.set(parent, [...(children.get(parent) ?? []), location]);
    }

    const nodes: LocationNode[] = [];
    const seen = new Set<number>();
    const visit = (parent: number | null, depth: number) => {
        for (const location of children.get(parent) ?? []) {
            if (seen.has(location.id)) {
                continue;
            }
            seen.add(location.id);
            nodes.push({ location, depth });
            visit(location.id, depth + 1);
        }
    };
    visit(null, 0);

    // Locations caught in a parent cycle are never reached from a root.
    for (const location of locations) {
        if (!seen.has(location.id)) {
            seen.add(location.id);
            nodes.push({ location, depth: 0 });
            visit(location.id, 1);
        }
    }

    return nodes;
}

/** Ids of every location below `id`, so a form can stop a location from moving under itself. */
export function descendantIds(locations: Location[], id: number): Set<number> {
    const found = new Set<number>();
    const queue = [id];
    while (queue.length > 0) {
        const current = queue.shift();
        for (const location of locations) {
            if (location.parent_id === current && location.id !== id && !found.has(location.id)) {
                found.add(location.id);
                queue.push(location.id);
            }
        }
    }
    return found;
}

/** Parent types the server accepts for each location type. */
export const allowedParentTypes: Record<LocationType, LocationType[]> = {
    building: [],
    floor: ['building'],
    area: ['floor', 'building'],
};
