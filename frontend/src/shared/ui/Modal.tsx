import { useEffect, type ReactNode } from 'react';
import { X } from 'lucide-react';
import { Button } from '@/shared/ui/Button';
import { cn } from '@/shared/utils/cn';

export interface ModalProps {
  open: boolean;
  title: string;
  description?: ReactNode;
  children?: ReactNode;
  confirmLabel?: string;
  cancelLabel?: string;
  confirmVariant?: 'primary' | 'danger' | 'warning';
  onConfirm?: () => void;
  onClose: () => void;
  /** Impide cerrar con click fuera (acciones irreversibles). */
  locked?: boolean;
}

/**
 * Modal de confirmacion.
 *
 * Se usa para las acciones irreversibles: cambiar de periodo, finalizar
 * partido, anular un evento.
 */
export function Modal({
  open,
  title,
  description,
  children,
  confirmLabel = 'Confirmar',
  cancelLabel = 'Cancelar',
  confirmVariant = 'primary',
  onConfirm,
  onClose,
  locked = false,
}: ModalProps) {
  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && !locked) onClose();
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [open, locked, onClose]);

  if (!open) return null;

  return (
    <div
      className="fixed inset-0 z-50 flex items-end justify-center bg-black/70 p-4 backdrop-blur-sm sm:items-center"
      role="dialog"
      aria-modal="true"
      aria-label={title}
      onClick={() => {
        if (!locked) onClose();
      }}
    >
      <div
        className={cn(
          'surface w-full max-w-lg rounded-2xl p-5 shadow-2xl',
          'animate-in fade-in zoom-in-95',
        )}
        onClick={(e) => e.stopPropagation()}
      >
        <div className="mb-3 flex items-start justify-between gap-4">
          <h3 className="text-lg font-semibold text-slate-100">{title}</h3>
          {!locked ? (
            <button
              type="button"
              onClick={onClose}
              className="rounded-lg p-1 text-slate-400 hover:bg-pitch-700 hover:text-slate-200"
              aria-label="Cerrar"
            >
              <X className="h-5 w-5" />
            </button>
          ) : null}
        </div>

        {description ? (
          <div className="mb-4 text-sm text-slate-300">{description}</div>
        ) : null}

        {children ? <div className="mb-4">{children}</div> : null}

        <div className="flex gap-2">
          {!locked ? (
            <Button variant="secondary" size="lg" block onClick={onClose}>
              {cancelLabel}
            </Button>
          ) : null}
          {onConfirm ? (
            <Button variant={confirmVariant} size="lg" block onClick={onConfirm}>
              {confirmLabel}
            </Button>
          ) : null}
        </div>
      </div>
    </div>
  );
}
