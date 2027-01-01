/* AirLink 播放器。播放区使用真实像素，标题和边线的尺寸单独计算。
 * 边线只占一个物理像素，拖动调整尺寸的命中区独立于边线。 */
#ifndef NOMINMAX
#define NOMINMAX
#endif
#include <windows.h>
#include <wchar.h>
#include <commctrl.h>
#include <dwmapi.h>
#include "airlink-brand.h"

struct airlink_bar {
    int width, height, title, edge, step;
    int hover, pressed;
    unsigned video_w, video_h;
    int fps;
    bool active, maximized, fullscreen, reveal, dirty, night;
    SDL_Texture *texture;
    int texture_w, texture_h;
    HICON mark;
    int mark_size;
    char name[128];
};

// 每个接收进程只有一个窗口。仅 SDL 主线程读写，计数线程只投递统计事件。
static struct airlink_bar airlink;

// 由同一 SDL 线程上的窗口管道调用。只更新标题纹理，不改解码画面。
void
airlink_set_night(bool night) {
    airlink.night = night;
    airlink.dirty = true;
}

static int
airlink_title_height(SDL_Window *window) {
    float scale = SDL_GetWindowDisplayScale(window);
    return (int)(34 * SDL_clamp(scale, 1.0f, 4.0f) + .5f);
}

static void
airlink_square_window(SDL_Window *window) {
    HWND hwnd = SDL_GetPointerProperty(SDL_GetWindowProperties(window),
                                       SDL_PROP_WINDOW_WIN32_HWND_POINTER, NULL);
    if (hwnd) {
        // 退出全屏时 SDL 会重置系统圆角和边框首选项。
        DWORD square = 1, none = 0xfffffffeu;
        DwmSetWindowAttribute(hwnd, 33, &square, sizeof(square));
        DwmSetWindowAttribute(hwnd, 34, &none, sizeof(none));
    }
}

static int
airlink_button(int x, int y) {
    if (y < 0 || y >= airlink.title || x >= airlink.width ||
            (airlink.fullscreen && !airlink.reveal)) return 0;
    int from_right = airlink.width-1-x;
    return from_right >= 3*airlink.step ? 0 : 3 - from_right/airlink.step;
}

static SDL_HitTestResult SDLCALL
airlink_hit(SDL_Window *window, const SDL_Point *where, void *data) {
    (void) data;
    SDL_WindowFlags flags = SDL_GetWindowFlags(window);
    if (flags & SDL_WINDOW_FULLSCREEN) return SDL_HITTEST_NORMAL;
    int x = where->x, y = where->y;
    if (!(flags & SDL_WINDOW_MAXIMIZED)) {
        int grip = MAX(5,airlink.title/6);
        bool left = x < grip, right = x >= airlink.width-grip;
        bool top = y < MAX(3,grip/2), bottom = y >= airlink.height-grip;
        if (top) return left ? SDL_HITTEST_RESIZE_TOPLEFT :
                        right ? SDL_HITTEST_RESIZE_TOPRIGHT : SDL_HITTEST_RESIZE_TOP;
        if (bottom) return left ? SDL_HITTEST_RESIZE_BOTTOMLEFT :
                          right ? SDL_HITTEST_RESIZE_BOTTOMRIGHT : SDL_HITTEST_RESIZE_BOTTOM;
        if (left) return SDL_HITTEST_RESIZE_LEFT;
        if (right) return SDL_HITTEST_RESIZE_RIGHT;
    }
    return y < airlink.title && !airlink_button(x,y)
        ? SDL_HITTEST_DRAGGABLE : SDL_HITTEST_NORMAL;
}

// SDL 的固定宽高比针对整个窗口。标题高度固定时，必须先扣除标题和
// 三条线，再按视频自身的比例缩放。只处理鼠标拖边，不约束最大化或全屏。
static LRESULT CALLBACK
airlink_sizing(HWND hwnd, UINT msg, WPARAM edge, LPARAM lp,
               UINT_PTR id, DWORD_PTR ref) {
    struct sc_screen *screen = (struct sc_screen *)ref;
    if (msg == WM_NCDESTROY) RemoveWindowSubclass(hwnd,airlink_sizing,id);
    if (msg != WM_SIZING || !screen->window_shown || !is_windowed(screen)
            || screen->render_fit == SC_RENDER_FIT_STRETCHED
            || !screen->content_size.width || !screen->content_size.height) {
        return DefSubclassProc(hwnd,msg,edge,lp);
    }
    RECT *r = (RECT *)lp;
    int header = airlink_title_height(screen->window);
    int w = MAX(1,r->right-r->left-2);
    int h = MAX(1,r->bottom-r->top-header-1);
    int vw = screen->content_size.width, vh = screen->content_size.height;
    // 从上下边拖动时高度优先。拖动四角时取相对变化更大的方向。
    bool vertical = edge == WMSZ_TOP || edge == WMSZ_BOTTOM;
    if (edge == WMSZ_TOPLEFT || edge == WMSZ_TOPRIGHT ||
            edge == WMSZ_BOTTOMLEFT || edge == WMSZ_BOTTOMRIGHT) {
        vertical = abs(w+2-airlink.width)*vh < abs(h+header+1-airlink.height)*vw;
    }
    if (vertical) w = h*vw/vh;
    else h = w*vh/vw;
    if (w < header*7-2) {w = header*7-2; h = w*vh/vw;}
    if (h < header*2-1) {h = header*2-1; w = h*vw/vh;}
    w += 2;
    h += header+1;
    if (edge == WMSZ_LEFT || edge == WMSZ_TOPLEFT || edge == WMSZ_BOTTOMLEFT)
        r->left = r->right-w;
    else r->right = r->left+w;
    if (edge == WMSZ_TOP || edge == WMSZ_TOPLEFT || edge == WMSZ_TOPRIGHT)
        r->top = r->bottom-h;
    else r->bottom = r->top+h;
    return TRUE;
}

static void
airlink_start_frame(struct sc_screen *screen) {
    SDL_Window *window = screen->window;
    airlink = (struct airlink_bar) {.fps = -1, .dirty = true};
    const char *night = SDL_getenv("AIRLINK_NIGHT_MODE");
    airlink_set_night(night && SDL_strcmp(night, "true") == 0);
    SDL_strlcpy(airlink.name,SDL_GetWindowTitle(window),sizeof(airlink.name));
    if (!screen->video) return;
    airlink.active = SDL_SetWindowHitTest(window,airlink_hit,NULL);
    if (!airlink.active) {
        SDL_SetWindowBordered(window,true);
    } else {
        int h = airlink_title_height(window);
        SDL_SetWindowMinimumSize(window,7*h,3*h);
        if (screen->window_aspect_ratio_lock) {
            HWND hwnd = SDL_GetPointerProperty(SDL_GetWindowProperties(window),
                SDL_PROP_WINDOW_WIN32_HWND_POINTER, NULL);
            if (hwnd) SetWindowSubclass(hwnd,airlink_sizing,1,(DWORD_PTR)screen);
            screen->window_aspect_ratio_lock = false;
        }
    }
    airlink_square_window(window);
}

static void
airlink_outer_size(struct sc_screen *screen, struct sc_size *size) {
    if (!airlink.active || !is_windowed(screen)) return;
    size->width = MIN(UINT16_MAX, (int)size->width + 2);
    size->height = MIN(UINT16_MAX, (int)size->height + airlink_title_height(screen->window) + 1);
}

static struct sc_size
sc_screen_get_window_size(struct sc_screen *screen) {
    struct sc_size size = sc_sdl_get_window_size_in_pixels(screen->window);
    if (!airlink.active) return size;
    SDL_WindowFlags flags = SDL_GetWindowFlags(screen->window);
    bool full = (flags & SDL_WINDOW_FULLSCREEN) != 0;
    bool zoom = (flags & SDL_WINDOW_MAXIMIZED) != 0;
    int h = airlink_title_height(screen->window);
    if (airlink.width != size.width || airlink.height != size.height ||
            airlink.fullscreen != full || airlink.maximized != zoom || airlink.title != h) {
        airlink.dirty = true;
        airlink.width = size.width;
        airlink.height = size.height;
        airlink.title = h;
        airlink.step = MIN(h*5/4, MAX(1, (int)size.width/10));
        airlink.maximized = zoom;
        airlink.fullscreen = full;
        airlink.edge = (full || zoom) ? 0 : 1;
        airlink.reveal = false;
        airlink.hover = airlink.pressed = 0;
    }
    size.width = MAX(1,(int)size.width - 2*airlink.edge);
    size.height = MAX(1,(int)size.height - (full ? 0 : h) - airlink.edge);
    return size;
}

/* AIRLINK_TITLE */
