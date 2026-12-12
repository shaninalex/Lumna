const DIGITS = '0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz';
const BASE = DIGITS.length;
const SMALLEST_INTEGER = 'A00000000000000000000000000';
export const DEFAULT_RANK = 'a0';

export function compareRanks(a: string, b: string): number {
    if (a < b) return -1;
    if (a > b) return 1;
    return 0;
}

function getIntegerLength(head: string): number {
    if (head >= 'a' && head <= 'z') {
        return head.charCodeAt(0) - 'a'.charCodeAt(0) + 2;
    }
    if (head >= 'A' && head <= 'Z') {
        return 'Z'.charCodeAt(0) - head.charCodeAt(0) + 2;
    }
    throw new Error(`Invalid rank head: ${head}`);
}

function getIntegerPart(key: string): string {
    const len = getIntegerLength(key[0]);
    if (key.length < len) {
        throw new Error(`Invalid rank key: ${key}`);
    }
    return key.slice(0, len);
}

function incrementInteger(x: string): string | null {
    const head = x[0];
    const digs = x.slice(1).split('');
    let carry = true;

    for (let i = digs.length - 1; carry && i >= 0; i--) {
        const d = DIGITS.indexOf(digs[i]) + 1;
        if (d === BASE) {
            digs[i] = DIGITS[0];
        } else {
            digs[i] = DIGITS[d];
            carry = false;
        }
    }
    if (!carry) {
        return head + digs.join('');
    }
    if (head === 'Z') {
        return DEFAULT_RANK;
    }
    if (head === 'z') {
        return null;
    }
    const h = String.fromCharCode(head.charCodeAt(0) + 1);
    if (h > 'a') {
        digs.push(DIGITS[0]);
    } else {
        digs.pop();
    }
    return h + digs.join('');
}

function decrementInteger(x: string): string | null {
    const head = x[0];
    const digs = x.slice(1).split('');
    let borrow = true;

    for (let i = digs.length - 1; borrow && i >= 0; i--) {
        const d = DIGITS.indexOf(digs[i]) - 1;
        if (d < 0) {
            digs[i] = DIGITS[BASE - 1];
        } else {
            digs[i] = DIGITS[d];
            borrow = false;
        }
    }
    if (!borrow) {
        return head + digs.join('');
    }
    if (head === 'a') {
        return 'Zz';
    }
    if (head === 'A') {
        return null;
    }
    const h = String.fromCharCode(head.charCodeAt(0) - 1);
    if (h < 'Z') {
        digs.push(DIGITS[BASE - 1]);
    } else {
        digs.pop();
    }
    return h + digs.join('');
}

function midpoint(a: string, b: string | null): string {
    if (b !== null) {
        let n = 0;
        while ((a[n] ?? DIGITS[0]) === b[n]) {
            n++;
        }
        if (n > 0) {
            return b.slice(0, n) + midpoint(a.slice(n), b.slice(n));
        }
    }

    const digitA = a ? DIGITS.indexOf(a[0]) : 0;
    const digitB = b ? DIGITS.indexOf(b[0]) : BASE;

    if (digitB - digitA > 1) {
        const mid = Math.round(0.5 * (digitA + digitB));
        return DIGITS[mid];
    }

    if (b && b.length > 1) {
        return b.slice(0, 1);
    }

    return DIGITS[digitA] + midpoint(a.slice(1), null);
}

/**
 * Generates a base-62 fractional-indexing key strictly between `a` and `b`.
 * Pass null/undefined for open bounds (prepend, append, or first item).
 */
export function generateKeyBetween(
    a?: string | null,
    b?: string | null,
): string {
    const lo = a || null;
    const hi = b || null;

    if (lo !== null && hi !== null && lo >= hi) {
        throw new Error(`Rank bounds out of order: ${lo} >= ${hi}`);
    }

    if (lo === null) {
        if (hi === null) {
            return DEFAULT_RANK;
        }
        const ib = getIntegerPart(hi);
        const fb = hi.slice(ib.length);
        if (ib === SMALLEST_INTEGER) {
            return ib + midpoint('', fb);
        }
        if (ib < hi) {
            return ib;
        }
        const res = decrementInteger(ib);
        if (res === null) {
            throw new Error('Cannot decrement rank below minimum');
        }
        return res;
    }

    if (hi === null) {
        const ia = getIntegerPart(lo);
        const fa = lo.slice(ia.length);
        const i = incrementInteger(ia);
        return i === null ? ia + midpoint(fa, null) : i;
    }

    const ia = getIntegerPart(lo);
    const fa = lo.slice(ia.length);
    const ib = getIntegerPart(hi);
    const fb = hi.slice(ib.length);

    if (ia === ib) {
        return ia + midpoint(fa, fb);
    }

    const i = incrementInteger(ia);
    if (i === null) {
        throw new Error('Cannot increment rank past maximum');
    }
    if (i < hi) {
        return i;
    }
    return ia + midpoint(fa, null);
}
