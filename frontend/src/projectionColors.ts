export interface ProjectionColors {
    BackgroundColor: string;
    TextColor: string;
    TitleColor: string;
    MetaColor: string;
    VerseIndicatorColor: string;
    VerseIndicatorTextColor: string;
    VerseIndicatorActiveColor: string;
    VerseIndicatorActiveTextColor: string;
}

export const DEFAULT_PROJECTION_COLORS: ProjectionColors = {
    BackgroundColor: '#000',
    TextColor: '#fff',
    TitleColor: '#eedc8dee',
    MetaColor: 'rgba(255, 255, 255, 0.6)',
    VerseIndicatorColor: 'rgba(255, 255, 255, 0.1)',
    VerseIndicatorTextColor: 'rgba(255, 255, 255, 0.6)',
    VerseIndicatorActiveColor: '#eedc8d',
    VerseIndicatorActiveTextColor: '#000',
};
