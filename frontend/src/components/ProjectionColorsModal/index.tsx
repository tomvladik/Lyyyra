import { ChangeEvent, useEffect } from 'react';
import { useTranslation } from 'react-i18next';
import { DEFAULT_PROJECTION_COLORS, ProjectionColors } from '../../projectionColors';
import styles from './index.module.less';

interface Props {
    isOpen: boolean;
    colors: ProjectionColors;
    onChange: (colors: ProjectionColors) => void;
    onClose: () => void;
}

const colorFields: Array<{ key: keyof ProjectionColors; label: string }> = [
    { key: 'BackgroundColor', label: 'backgroundColor' },
    { key: 'TextColor', label: 'textColor' },
    { key: 'TitleColor', label: 'titleColor' },
    { key: 'MetaColor', label: 'metaColor' },
    { key: 'VerseIndicatorColor', label: 'verseIndicatorColor' },
    { key: 'VerseIndicatorTextColor', label: 'verseIndicatorTextColor' },
    { key: 'VerseIndicatorActiveColor', label: 'verseIndicatorActiveColor' },
    { key: 'VerseIndicatorActiveTextColor', label: 'verseIndicatorActiveTextColor' },
];

const toColorInputValue = (value: string): string => {
    if (/^#[0-9a-f]{6}$/i.test(value)) {
        return value;
    }
    if (/^#[0-9a-f]{8}$/i.test(value)) {
        return value.slice(0, 7);
    }
    if (/^#[0-9a-f]{3}$/i.test(value)) {
        return `#${value[1]}${value[1]}${value[2]}${value[2]}${value[3]}${value[3]}`;
    }
    const rgbMatch = value.match(/^rgba?\(\s*(\d{1,3})\s*,\s*(\d{1,3})\s*,\s*(\d{1,3})/i);
    if (rgbMatch) {
        return `#${[1, 2, 3]
            .map(index => Number(rgbMatch[index]).toString(16).padStart(2, '0'))
            .join('')}`;
    }
    return '#000000';
};

export function ProjectionColorsModal({ isOpen, colors, onChange, onClose }: Props) {
    const { t } = useTranslation();

    useEffect(() => {
        if (!isOpen) {
            return;
        }
        const handleKeyDown = (event: KeyboardEvent) => {
            if (event.key === 'Escape') {
                onClose();
            }
        };
        window.addEventListener('keydown', handleKeyDown);
        return () => window.removeEventListener('keydown', handleKeyDown);
    }, [isOpen, onClose]);

    const updateColor = (key: keyof ProjectionColors, value: string) => {
        onChange({ ...colors, [key]: value });
    };

    const swapBackgroundAndText = () => {
        onChange({
            ...colors,
            BackgroundColor: colors.TextColor,
            TextColor: colors.BackgroundColor,
        });
    };

    if (!isOpen) {
        return null;
    }

    return (
        <div
            className={styles.modalOverlay}
            onMouseDown={event => {
                if (event.target === event.currentTarget) {
                    onClose();
                }
            }}
        >
            <div className={styles.modalContent} role="dialog" aria-modal="true" aria-labelledby="projection-colors-title">
                <div className={styles.modalHeader}>
                    <h2 id="projection-colors-title" className={styles.modalTitle}>{t('projectionColors.title')}</h2>
                    <button
                        type="button"
                        className={styles.closeButton}
                        onClick={onClose}
                        title={t('common.close')}
                        aria-label={t('common.close')}
                    >
                        ×
                    </button>
                </div>
                <div className={styles.fields}>
                    {colorFields.map(field => {
                        const label = t(`projectionColors.fields.${field.label}`);
                        return (
                            <div className={styles.field} key={field.key}>
                                <label className={styles.fieldLabel} htmlFor={`projection-${field.key}`}>{label}</label>
                                <div className={styles.fieldInputs}>
                                    <input
                                        className={styles.colorPicker}
                                        type="color"
                                        value={toColorInputValue(colors[field.key])}
                                        onChange={(event: ChangeEvent<HTMLInputElement>) => updateColor(field.key, event.target.value)}
                                        aria-label={label}
                                    />
                                    <input
                                        id={`projection-${field.key}`}
                                        className={styles.colorInput}
                                        type="text"
                                        value={colors[field.key]}
                                        onChange={(event: ChangeEvent<HTMLInputElement>) => updateColor(field.key, event.target.value)}
                                    />
                                </div>
                            </div>
                        );
                    })}
                </div>
                <div className={styles.actions}>
                    <button
                        type="button"
                        className={styles.swapButton}
                        onClick={swapBackgroundAndText}
                    >
                        {t('projectionColors.swap')}
                    </button>
                    <button
                        type="button"
                        className={styles.resetButton}
                        onClick={() => onChange({ ...DEFAULT_PROJECTION_COLORS })}
                    >
                        {t('projectionColors.reset')}
                    </button>
                    <button type="button" className={styles.doneButton} onClick={onClose}>
                        {t('projectionColors.done')}
                    </button>
                </div>
            </div>
        </div>
    );
}
