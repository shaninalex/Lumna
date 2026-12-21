export interface Member {
    id: number;
    identityId: number;
    workspaceId: number;
    email: string;
    fullName: string;
    image?: string;
    role: string;
    dateJoined: Date;
}
