import { useEffect, useId, useState } from 'react';

import type { ApproachPhoto } from '../types/portfolio';

type Props = {
    title: string;
    photos: ApproachPhoto[];
    onOpen?: (index: number) => void;
};

const PLACEHOLDERS = 3;

export default function PhotoCarousel({ title, photos, onOpen }: Props) {
    const labelId = useId();
    const slides =
        photos.length > 0
            ? photos
            : Array.from({ length: PLACEHOLDERS }, (_, i) => ({
                  id: -(i + 1),
                  image_url: '',
                  alt_text: `Espacio para fotografía ${i + 1}`,
                  sort_order: i,
                  placeholder: true as const,
              }));

    const [index, setIndex] = useState(0);
    const total = slides.length;
    const current = slides[((index % total) + total) % total];

    useEffect(() => {
        setIndex(0);
    }, [photos.length, title]);

    const go = (delta: number) => {
        setIndex((value) => (value + delta + total) % total);
    };

    return (
        <div className="space-y-4" role="region" aria-roledescription="carrusel" aria-labelledby={labelId}>
            <div className="relative overflow-hidden bg-soft">
                <div className="aspect-[4/3]">
                    {'placeholder' in current && current.placeholder ? (
                        <div className="flex h-full w-full flex-col items-center justify-center gap-2 border border-dashed border-line px-6 text-center text-mute">
                            <span className="font-display text-2xl text-ink/40">{title}</span>
                            <span className="text-sm">{current.alt_text}</span>
                        </div>
                    ) : (
                        <button
                            type="button"
                            className="h-full w-full cursor-zoom-in"
                            onClick={() => onOpen?.(index)}
                            aria-label={`Ampliar ${(current as ApproachPhoto).alt_text ?? title}`}
                        >
                            <img
                                src={(current as ApproachPhoto).image_url}
                                alt={(current as ApproachPhoto).alt_text ?? title}
                                className="h-full w-full object-cover"
                            />
                        </button>
                    )}
                </div>

                <button
                    type="button"
                    onClick={() => go(-1)}
                    className="absolute top-1/2 left-3 -translate-y-1/2 rounded-full border border-line bg-paper/90 px-3 py-2 text-sm text-ink shadow-sm hover:bg-paper"
                    aria-label="Fotografía anterior"
                >
                    ←
                </button>
                <button
                    type="button"
                    onClick={() => go(1)}
                    className="absolute top-1/2 right-3 -translate-y-1/2 rounded-full border border-line bg-paper/90 px-3 py-2 text-sm text-ink shadow-sm hover:bg-paper"
                    aria-label="Fotografía siguiente"
                >
                    →
                </button>
            </div>

            <div className="flex items-center justify-between gap-4">
                <p id={labelId} className="text-sm text-mute">
                    {index + 1} / {total}
                </p>
                <div className="flex flex-wrap justify-end gap-2" role="tablist" aria-label={`Indicadores de ${title}`}>
                    {slides.map((slide, i) => (
                        <button
                            key={slide.id}
                            type="button"
                            role="tab"
                            aria-selected={i === index}
                            aria-label={`Ir a la fotografía ${i + 1}`}
                            onClick={() => setIndex(i)}
                            className={`h-2.5 w-2.5 rounded-full transition ${
                                i === index ? 'bg-ink' : 'bg-line hover:bg-mute/40'
                            }`}
                        />
                    ))}
                </div>
            </div>
        </div>
    );
}
