import { Component, inject, OnInit } from '@angular/core';
import { DatePipe } from '@angular/common';
import { MatButton } from '@angular/material/button';
import { MatChipsModule } from '@angular/material/chips';
import { MatTableModule } from '@angular/material/table';
import { Store } from '@ngrx/store';
import { actionActiveSession, selectActiveSession } from '@entities/session';
import { standardTimeFormat } from '@shared/utils';

@Component({
    imports: [DatePipe, MatButton, MatChipsModule, MatTableModule],
    selector: 'lu-manage-sessions-feature',
    template: `
        <div class="d-flex justify-content-between align-items-center mb-3">
            <h3 class="m-0">Active Sessions</h3>
            <button
                matButton="tonal"
                class="lu-danger"
                [disabled]="otherCount() === 0"
                (click)="revokeOthers()"
            >
                Sign out all other sessions
            </button>
        </div>

        <table mat-table [dataSource]="sessions()" class="w-100">
            <ng-container matColumnDef="device">
                <th mat-header-cell *matHeaderCellDef>Device</th>
                <td mat-cell *matCellDef="let session">
                    <div class="d-flex align-items-center gap-2">
                        <span>{{ session.userAgent || 'Unknown device' }}</span>
                        @if (session.isCurrent) {
                            <mat-chip-set>
                                <mat-chip highlighted>Current session</mat-chip>
                            </mat-chip-set>
                        }
                    </div>
                </td>
            </ng-container>
            <ng-container matColumnDef="ip">
                <th mat-header-cell *matHeaderCellDef>IP</th>
                <td mat-cell *matCellDef="let session">{{ session.ip || '—' }}</td>
            </ng-container>
            <ng-container matColumnDef="lastSeen">
                <th mat-header-cell *matHeaderCellDef>Last active</th>
                <td mat-cell *matCellDef="let session">
                    {{ session.lastSeenAt | date: standardTimeFormat }}
                </td>
            </ng-container>
            <ng-container matColumnDef="created">
                <th mat-header-cell *matHeaderCellDef>Signed in</th>
                <td mat-cell *matCellDef="let session">
                    {{ session.createdAt | date: standardTimeFormat }}
                </td>
            </ng-container>
            <ng-container matColumnDef="actions">
                <th mat-header-cell *matHeaderCellDef></th>
                <td mat-cell *matCellDef="let session" class="text-end">
                    <button
                        matButton="tonal"
                        class="lu-danger"
                        (click)="revoke(session.id)"
                    >
                        Revoke
                    </button>
                </td>
            </ng-container>

            <tr mat-header-row *matHeaderRowDef="columns"></tr>
            <tr mat-row *matRowDef="let row; columns: columns"></tr>
        </table>
    `,
})
export class ManageSessionsFeature implements OnInit {
    protected readonly standardTimeFormat = standardTimeFormat;
    private store = inject(Store);
    sessions = this.store.selectSignal(selectActiveSession.all);
    otherCount = this.store.selectSignal(selectActiveSession.otherCount);
    readonly columns = ['device', 'ip', 'lastSeen', 'created', 'actions'];

    ngOnInit(): void {
        this.store.dispatch(actionActiveSession.load());
    }

    revoke(sessionId: number): void {
        this.store.dispatch(actionActiveSession.revoke({ sessionId }));
    }

    revokeOthers(): void {
        this.store.dispatch(actionActiveSession.revokeOthers());
    }
}
