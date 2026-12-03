import { Button } from '../ui/Button'
import { Modal } from '../ui/Modal'
import { PollQRCodeCard } from './PollQRCodeCard'

export function SharePollModal({ open, onClose, poll }) {
  return (
    <Modal
      open={open}
      onClose={onClose}
      title="Share Public Poll"
      description={
        poll
          ? `Anyone with this link can participate in "${poll.title}" without creating an account.`
          : undefined
      }
      size="sm"
      footer={
        <Button variant="secondary" size="sm" onClick={onClose}>
          Done
        </Button>
      }
    >
      {poll && (
        <PollQRCodeCard shareId={poll.shareId} pollTitle={poll.title} compact />
      )}
    </Modal>
  )
}
