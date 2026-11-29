import { ProjectionColors } from './projectionColors';

export interface AppStatus {
    SearchPattern: string;
    WebResourcesReady: boolean;
    SongsReady: boolean;
    DatabaseReady: boolean;
    IsProgress: boolean;
    ProgressMessage: string;
    ProgressKey?: string;
    ProgressCurrent?: number;
    ProgressTotal?: number;
    ProgressPercent: number;
    LastSave: string;
    Sorting: SortingOption;
    BuildVersion?: string;
    ProjectionColors?: ProjectionColors;
}

export type SortingOption = 'entry' | 'title' | 'authorMusic' | 'authorLyric';

export const isEqualAppStatus = (status1: AppStatus, status2: AppStatus): boolean => {
    return (
        status1.WebResourcesReady === status2.WebResourcesReady &&
        status1.SongsReady === status2.SongsReady &&
        status1.IsProgress === status2.IsProgress &&
        status1.DatabaseReady === status2.DatabaseReady &&
        status1.Sorting === status2.Sorting &&
        status1.SearchPattern === status2.SearchPattern &&
        status1.ProgressMessage === status2.ProgressMessage &&
        status1.ProgressKey === status2.ProgressKey &&
        status1.ProgressCurrent === status2.ProgressCurrent &&
        status1.ProgressTotal === status2.ProgressTotal &&
        status1.ProgressPercent === status2.ProgressPercent &&
        status1.BuildVersion === status2.BuildVersion
    );
};