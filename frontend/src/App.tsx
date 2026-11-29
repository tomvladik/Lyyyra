import { MouseEvent, useCallback, useEffect, useMemo, useRef, useState } from 'react';
import * as go from '../wailsjs/go/app/App';
import './App.less';
import { AppStatus, isEqualAppStatus, SortingOption } from "./AppStatus";
import { InfoBox } from './components/InfoBox';
import { ProjectionColorsModal } from './components/ProjectionColorsModal';
import { SelectedSongsPanel } from './components/SelectedSongsPanel';
import StatusPanel from './components/StatusPanel';
import { INITIAL_LOAD_DELAY, STATUS_POLL_INTERVAL } from './constants';
import { DataContext } from './main';
import { SelectedSong } from './models';
import { SongList } from './pages/SongList';
import { DEFAULT_PROJECTION_COLORS, ProjectionColors } from './projectionColors';
import { SelectionContext } from './selectionContext';


const createInitialStatus = (): AppStatus => ({
    SearchPattern: '',
    WebResourcesReady: false,
    SongsReady: false,
    DatabaseReady: false,
    IsProgress: true,
    ProgressMessage: 'Nacitam stav...',
    ProgressPercent: 0,
    LastSave: '',
    Sorting: 'entry' as SortingOption,
    BuildVersion: 'dev',
});

function App() {
    const [status, setStatus] = useState<AppStatus>(() => createInitialStatus());

    const [isStatusPanelVisible, setIsStatusPanelVisible] = useState(false);
    const [isProjectionColorsVisible, setIsProjectionColorsVisible] = useState(false);
    const [projectionColors, setProjectionColors] = useState<ProjectionColors>(DEFAULT_PROJECTION_COLORS);
    const projectionColorsLoadedRef = useRef(false);
    const [selectedSongs, setSelectedSongs] = useState<SelectedSong[]>([]);
    const [sourceFilter, setSourceFilter] = useState<string>(
        () => window.localStorage.getItem('sourceFilter') ?? ''
    );

    const updateSourceFilter = useCallback((f: string) => {
        setSourceFilter(f);
        window.localStorage.setItem('sourceFilter', f);
    }, []);

    const loadSongs = () => {
        setStatus(prev => ({ ...prev, IsProgress: true }));

        go.DownloadEz()
            .then(() => {
                fetchStatus();
            })
            .catch((error: Error) => {
                console.error("Error during download:", error);
                fetchStatus();
            });
    }

    const fetchStatus = useCallback(async () => {
        try {
            // Assume fetchData returns a Promise
            const goStatus = await go.GetStatus();
            if (!projectionColorsLoadedRef.current && goStatus.ProjectionColors) {
                setProjectionColors({ ...DEFAULT_PROJECTION_COLORS, ...goStatus.ProjectionColors });
                projectionColorsLoadedRef.current = true;
            }
            const newStatus: AppStatus = {
                ...goStatus,
                Sorting: goStatus.Sorting as SortingOption,
                ProgressMessage: goStatus.ProgressMessage || '',
                ProgressKey: goStatus.ProgressKey || '',
                ProgressCurrent: goStatus.ProgressCurrent || 0,
                ProgressTotal: goStatus.ProgressTotal || 0,
                ProgressPercent: goStatus.ProgressPercent || 0
            };
            setStatus(prev => (isEqualAppStatus(newStatus, prev) ? prev : newStatus));
        } catch (error) {
            console.error("Error fetching status:", error);
        }
    }, []);

    // useEffect with an empty dependency array runs once when the component mounts
    useEffect(() => {
        fetchStatus();
        const timer = setTimeout(() => {
            fetchStatus();
        }, INITIAL_LOAD_DELAY);
        return () => clearTimeout(timer);
    }, [fetchStatus]);

    useEffect(() => {
        if (!status.IsProgress) {
            return;
        }
        const id = setInterval(fetchStatus, STATUS_POLL_INTERVAL);
        return () => clearInterval(id);
    }, [status.IsProgress, fetchStatus]);

    const updateStatus = (newStatus: Partial<AppStatus>) => {
        setStatus(prevStatus => {
            const merged = { ...prevStatus, ...newStatus };
            if (newStatus.Sorting && newStatus.Sorting !== prevStatus.Sorting) {
                go.SaveSorting(newStatus.Sorting);
            }
            return merged;
        });
    };

    const updateProjectionColors = (colors: ProjectionColors) => {
        setProjectionColors(colors);
        go.SaveProjectionColors(colors).catch(error => console.error("Error saving projection colors:", error));
    };

    const handleBackgroundDoubleClick = (_event: MouseEvent<HTMLDivElement>) => {
        if (!isStatusPanelVisible) {
            setIsStatusPanelVisible(true);
        }
    };

    const addSongToSelection = useCallback((song: SelectedSong) => {
        setSelectedSongs(prev => {
            if (prev.some(existing => existing.id === song.id)) {
                return prev;
            }
            return [...prev, song];
        });
    }, []);

    const removeSongFromSelection = useCallback((id: number) => {
        setSelectedSongs(prev => prev.filter(song => song.id !== id));
    }, []);

    const clearSelection = useCallback(() => setSelectedSongs([]), []);

    const isSongSelected = useCallback((id: number) => selectedSongs.some(song => song.id === id), [selectedSongs]);

    const dataContextValue = useMemo(() => ({ status, updateStatus, sourceFilter, setSourceFilter: updateSourceFilter }), [status, sourceFilter, updateSourceFilter]);
    const selectionContextValue = useMemo(
        () => ({ selectedSongs, addSongToSelection, removeSongFromSelection, clearSelection, isSongSelected }),
        [selectedSongs, addSongToSelection, removeSongFromSelection, clearSelection, isSongSelected]
    );

    return (
        <DataContext.Provider value={dataContextValue}>
            <SelectionContext.Provider value={selectionContextValue}>
                <div
                    id="App"
                    className="AppShell"
                    onDoubleClick={handleBackgroundDoubleClick}
                >
                    <header className="header" style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                        <InfoBox
                            loadSongs={loadSongs}
                            isStatusPanelVisible={isStatusPanelVisible}
                            onToggleStatusPanel={() => setIsStatusPanelVisible(v => !v)}
                            onToggleProjectionColors={() => setIsProjectionColorsVisible(true)}
                        />
                    </header>
                    <main className={selectedSongs.length ? "ContentShell ContentShell--withPanel" : "ContentShell"}>
                        <div className="SongScrollArea">
                            <SongList />
                        </div>
                        {selectedSongs.length > 0 && <div className="SongScrollArea">
                            <SelectedSongsPanel colors={projectionColors} />
                        </div>
                        }
                    </main>
                    {isStatusPanelVisible && (
                        <footer className="footer">
                            <StatusPanel onHide={() => setIsStatusPanelVisible(false)} />
                        </footer>
                    )}
                </div>
                <ProjectionColorsModal
                    isOpen={isProjectionColorsVisible}
                    colors={projectionColors}
                    onChange={updateProjectionColors}
                    onClose={() => setIsProjectionColorsVisible(false)}
                />
            </SelectionContext.Provider>
        </DataContext.Provider>
    )
}

export default App
