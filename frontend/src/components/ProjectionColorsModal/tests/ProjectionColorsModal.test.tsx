import '@testing-library/jest-dom';
import { fireEvent, render, screen } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { DEFAULT_PROJECTION_COLORS, ProjectionColors } from '../../../projectionColors';
import { ProjectionColorsModal } from '../index';

const mockT = vi.fn((key: string) => {
    const translations: Record<string, string> = {
        'common.close': 'Close',
        'projectionColors.title': 'Projection colors',
        'projectionColors.done': 'Done',
        'projectionColors.swap': 'Swap background and text',
        'projectionColors.reset': 'Reset to defaults',
        'projectionColors.fields.backgroundColor': 'Background',
        'projectionColors.fields.titleColor': 'Song title',
        'projectionColors.fields.shortcutHintColor': 'Keyboard shortcuts',
    };
    return translations[key] || key;
});

vi.mock('react-i18next', () => ({
    useTranslation: () => ({ t: mockT }),
}));

const createColors = (): ProjectionColors => ({
    ...DEFAULT_PROJECTION_COLORS,
    BackgroundColor: '#010203',
});

describe('<ProjectionColorsModal />', () => {
    const mockOnChange = vi.fn();
    const mockOnClose = vi.fn();

    beforeEach(() => {
        vi.clearAllMocks();
    });

    const renderModal = (isOpen = true) => render(
        <ProjectionColorsModal
            isOpen={isOpen}
            colors={createColors()}
            onChange={mockOnChange}
            onClose={mockOnClose}
        />
    );

    it('does not render when isOpen is false', () => {
        renderModal(false);

        expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    });

    it('renders color values from props', () => {
        renderModal();

        expect(screen.getByRole('heading', { name: 'Projection colors' })).toBeInTheDocument();
        expect(screen.getByRole('textbox', { name: 'Background' })).toHaveValue('#010203');
        expect(screen.getByRole('textbox', { name: 'Song title' })).toHaveValue('#8a7500');
        expect(screen.getByRole('textbox', { name: 'Keyboard shortcuts' })).toHaveValue('#757575');
        expect(screen.queryByRole('textbox', { name: /verse indicator/i })).not.toBeInTheDocument();
    });

    it('reports text color changes immediately', () => {
        renderModal();

        fireEvent.change(screen.getByRole('textbox', { name: 'Background' }), {
            target: { value: '#abcdef' },
        });

        expect(mockOnChange).toHaveBeenCalledWith(expect.objectContaining({ BackgroundColor: '#abcdef' }));
    });

    it('reports color picker changes immediately', () => {
        renderModal();

        fireEvent.change(screen.getAllByLabelText('Song title')[0], {
            target: { value: '#123456' },
        });

        expect(mockOnChange).toHaveBeenCalledWith(expect.objectContaining({ TitleColor: '#123456' }));
    });

    it('swaps background and text colors immediately', () => {
        renderModal();

        fireEvent.click(screen.getByRole('button', { name: 'Swap background and text' }));

        expect(mockOnChange).toHaveBeenCalledWith(expect.objectContaining({
            BackgroundColor: '#fff',
            TextColor: '#010203',
        }));
    });

    it('resets colors to defaults immediately', () => {
        renderModal();

        fireEvent.click(screen.getByRole('button', { name: 'Reset to defaults' }));

        expect(mockOnChange).toHaveBeenCalledWith(DEFAULT_PROJECTION_COLORS);
    });

    it('closes on Escape', () => {
        renderModal();

        fireEvent.keyDown(window, { key: 'Escape' });

        expect(mockOnClose).toHaveBeenCalledTimes(1);
    });

    it('closes from the Done button', () => {
        renderModal();

        fireEvent.click(screen.getByRole('button', { name: 'Done' }));

        expect(mockOnClose).toHaveBeenCalledTimes(1);
    });
});
