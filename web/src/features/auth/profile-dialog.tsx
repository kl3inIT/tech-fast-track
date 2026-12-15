import { toast } from "sonner"

import type { AccountBody } from "@/api/generated"
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { ProfileForm } from "@/features/auth/profile-form"

export function ProfileDialog({
  account,
  open,
  onOpenChange,
}: {
  account: AccountBody
  open: boolean
  onOpenChange: (open: boolean) => void
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Hồ sơ của tôi</DialogTitle>
          <DialogDescription>{account.email}</DialogDescription>
        </DialogHeader>
        {open && (
          <ProfileForm
            account={account}
            submitLabel="Lưu"
            onSaved={() => {
              onOpenChange(false)
              toast.success("Đã lưu hồ sơ.")
            }}
          />
        )}
      </DialogContent>
    </Dialog>
  )
}
