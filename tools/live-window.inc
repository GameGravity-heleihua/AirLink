/* AirLink：只从本进程继承的单向管道接收固定长度的本机显示选项。
 * 在 SDL 主线程执行，不发送键鼠，不对其他窗口或手机执行操作。 */
#include <windows.h>

extern void airlink_set_night(bool night);

static HANDLE
airlink_window_pipe(void) {
    if (!getenv("AIRLINK_WINDOW_PIPE")) return NULL;
    HANDLE pipe = GetStdHandle(STD_INPUT_HANDLE);
    if (!pipe || pipe == INVALID_HANDLE_VALUE ||
        GetFileType(pipe) != FILE_TYPE_PIPE) return NULL;
    LOGI("AirLink window ready");
    return pipe;
}

static void
airlink_window_apply(struct sc_screen *screen, const uint8_t b[8]) {
    uint32_t seq = (uint32_t) b[0] << 24 | (uint32_t) b[1] << 16
                 | (uint32_t) b[2] << 8 | b[3];
    // 日夜切换独立于缩放、置顶和全屏。首帧之前也先记住用户选择。
    if (seq == 0 && b[4] == 0x80 && b[5] <= 1 && !b[6] && !b[7]) {
        airlink_set_night(b[5] != 0);
        if (screen->window_shown && screen->video) {
            SDL_Event draw = {0};
            draw.type = SDL_EVENT_WINDOW_EXPOSED;
            sc_screen_handle_event(screen, &draw);
        }
        LOGI("AirLink window theme %s", b[5] ? "night" : "day");
        return;
    }
    unsigned ok = 0;
    if (screen->window_shown && screen->video && !(b[4] & ~7u)) {
        if ((b[4] & 1) && b[5] <= 2) {
            const enum sc_render_fit fit[] = {
                SC_RENDER_FIT_LETTERBOX, SC_RENDER_FIT_UNSCALED,
                SC_RENDER_FIT_STRETCHED,
            };
            screen->render_fit = fit[b[5]];
            ok |= 1;
        }
        if ((b[4] & 2) && b[6] <= 1 &&
            SDL_SetWindowAlwaysOnTop(screen->window, b[6] != 0)) {
            ok |= 2;
        }
        if ((b[4] & 4) && b[7] <= 1 &&
            SDL_SetWindowFullscreen(screen->window, b[7] != 0)) {
            SDL_SyncWindow(screen->window);
            ok |= 4;
        }
        SDL_WindowFlags flags = SDL_GetWindowFlags(screen->window);
        if (!!(flags & SDL_WINDOW_ALWAYS_ON_TOP) != !!b[6]) ok &= ~2u;
        if (!!(flags & SDL_WINDOW_FULLSCREEN) != !!b[7]) ok &= ~4u;
        if (ok) {
            SDL_Event draw = {0};
            draw.type = SDL_EVENT_WINDOW_EXPOSED;
            sc_screen_handle_event(screen, &draw);
        }
    }
    LOGI("AirLink window ack %" PRIu32 " %u", seq, ok);
}

static bool
airlink_window_wait(struct sc_screen *screen, HANDLE *pipe, SDL_Event *event) {
    // 静止画面时也处理设置，不阻塞渲染线程等待输入。
    while (*pipe) {
        DWORD available = 0;
        if (!PeekNamedPipe(*pipe, NULL, 0, NULL, &available, NULL)) {
            *pipe = NULL;
            break;
        }
        if (available >= 8) {
            uint8_t packet[8];
            DWORD count;
            if (!ReadFile(*pipe, packet, sizeof(packet), &count, NULL)
                    || count != sizeof(packet)) {
                *pipe = NULL;
                break;
            }
            airlink_window_apply(screen, packet);
        }
        if (SDL_WaitEventTimeout(event, 70)) return true;
    }
    return SDL_WaitEvent(event);
}
