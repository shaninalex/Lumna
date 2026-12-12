import type { ActiveSession } from '../model/session.model';

export interface ActiveSessionDTO {
    id: number;
    ip: string;
    user_agent: string;
    created_at: string;
    last_seen_at: string;
    idle_expires_at: string;
    absolute_expires_at: string;
    is_current: boolean;
}

export function toActiveSession(dto: ActiveSessionDTO): ActiveSession {
    return {
        id: dto.id,
        ip: dto.ip,
        userAgent: dto.user_agent,
        createdAt: new Date(dto.created_at),
        lastSeenAt: new Date(dto.last_seen_at),
        idleExpiresAt: new Date(dto.idle_expires_at),
        absoluteExpiresAt: new Date(dto.absolute_expires_at),
        isCurrent: dto.is_current,
    };
}

export function toActiveSessions(dtos: ActiveSessionDTO[]): ActiveSession[] {
    return dtos.map((d) => toActiveSession(d));
}
