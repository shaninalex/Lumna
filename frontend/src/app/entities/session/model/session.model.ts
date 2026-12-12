export interface ActiveSession {
    id: number;
    ip: string;
    userAgent: string;
    createdAt: Date;
    lastSeenAt: Date;
    idleExpiresAt: Date;
    absoluteExpiresAt: Date;
    isCurrent: boolean;
}
