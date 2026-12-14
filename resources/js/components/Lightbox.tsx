import { useEffect } from 'react';

type Props = {
    open: boolean;
    src: string;
    alt: string;
    onClose: () => void;
    onPrev?: () => void;
    onNext?: () => void;
};

export default function Lightbox({ open, src, alt, onClose, onPrev, onNext }: Props) {
    useEffect(() => {
        if (!open) {
            return;
        }

        const onKey = (event: KeyboardEvent) => {
            if (event.key === 'Escape') {
                onClose();
            }
            if (event.key === 'ArrowLeft') {
                onPrev?.();
            }
            if (event.key === 'ArrowRight') {
                onNext?.();
            }
        };

        document.addEventListener('keydown', onKey);
        const previous = document.body.style.overflow;
        document.body.style.overflow = 'hidden';

        return () => {
            document.removeEventListener('keydown', onKey);
            document.body.style.overflow = previous;
        };
    }, [open, onClose, onPrev, onNext]);

    if (!open) {
        return null;
    }

    return (
        <div
            className="fixed inset-0 z-50 flex items-center justify-center bg-ink/85 p-4"
            role="dialog"
            aria-modal="true"
            aria-label={alt}
            onClick={onClose}
        >
            <button
                type="button"
                className="absolute top-4 right-4 rounded border border-white/30 px-3 py-1.5 text-sm text-white"
                onClick={onClose}
            >
                Cerrar
            </button>
            {onPrev ? (
                <button
                    type="button"
                    className="absolute top-1/2 left-4 -translate-y-1/2 rounded-full border border-white/30 px-3 py-2 text-white"
                    onClick={(event) => {
                        event.stopPropagation();
                        onPrev();
                    }}
                    aria-label="Anterior"
                >
                    ←
                </button>
            ) : null}
            {onNext ? (
                <button
                    type="button"
                    className="absolute top-1/2 right-4 -translate-y-1/2 rounded-full border border-white/30 px-3 py-2 text-white"
                    onClick={(event) => {
                        event.stopPropagation();
                        onNext();
                    }}
                    aria-label="Siguiente"
                >
                    →
                </button>
            ) : null}
            <img
                src={src}
                alt={alt}
                className="max-h-[88vh] max-w-[92vw] object-contain"
                onClick={(event) => event.stopPropagation()}
            />
        </div>
    );
}
