import { Component, inject } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { MAT_DIALOG_DATA, MatDialog, MatDialogModule, MatDialogRef } from '@angular/material/dialog';
import { MatButton } from '@angular/material/button';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatIcon } from '@angular/material/icon';
import { MatInput } from '@angular/material/input';
import { Store } from '@ngrx/store';
import { actionUser } from '@entities/user';

@Component({
    imports: [MatButton, MatIcon],
    selector: 'lu-account-remove-feature',
    template: `
        <div class="lu-banner lu-banner--danger" role="alert">
            <mat-icon>error</mat-icon>
            <div class="flex-grow-1">
                <h4 class="mt-0">Danger!</h4>
                <p>Deleting your account permanently removes your profile and signs out all active sessions.</p>
                <button matButton="filled" class="lu-danger" (click)="openConfirmationWindow()">Remove</button>
            </div>
        </div>
    `,
})
export class AccountRemoveFeature {
    dialog = inject(MatDialog);
    private store = inject(Store);

    openConfirmationWindow(): void {
        const dialogRef = this.dialog.open<AccountRemoveFeatureDialog, object, dialogData>(AccountRemoveFeatureDialog, {
            width: '400px',
            data: {},
        });

        dialogRef.afterClosed().subscribe((data) => {
            if (!data || !data.confirm) {
                return;
            }
            this.store.dispatch(actionUser.delete({ currentPassword: data.currentPassword }));
        });
    }
}

interface dialogData {
    confirm: boolean;
    currentPassword?: string;
}

@Component({
    selector: 'lu-account-remove-feature-dialog',
    imports: [FormsModule, MatDialogModule, MatButton, MatFormFieldModule, MatInput],
    template: `
        <h2 mat-dialog-title>Delete account</h2>
        <mat-dialog-content>
            <p>Confirm your current password to delete your account.</p>
            <mat-form-field class="w-100">
                <mat-label>Current password</mat-label>
                <input matInput type="password" [(ngModel)]="currentPassword" />
            </mat-form-field>
        </mat-dialog-content>
        <mat-dialog-actions align="end">
            <button type="button" matButton (click)="dialogRef.close({ confirm: false })">Cancel</button>
            <button
                type="button"
                matButton="filled"
                class="lu-danger"
                [disabled]="!currentPassword"
                (click)="dialogRef.close({ confirm: true, currentPassword })"
            >
                Delete
            </button>
        </mat-dialog-actions>
    `,
})
export class AccountRemoveFeatureDialog {
    dialogRef = inject<MatDialogRef<AccountRemoveFeatureDialog, dialogData>>(MatDialogRef);
    data = inject(MAT_DIALOG_DATA);
    currentPassword = '';
}
