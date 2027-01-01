// 在 sc_screen_handle_event 之前处理标题栏事件。鼠标移动只在进入或离开
// 按钮时重绘，定时刷新标题不会计入视频的渲染帧率。
static bool
airlink_bar_event(struct sc_screen *screen, const SDL_Event *event) {
    if (!screen->video || !screen->window_shown) return false;
    if (event->type == SC_EVENT_AIRLINK_STATS) {
        if (airlink.fps != event->user.code) {
            airlink_publish(screen,event->user.code);
            if (airlink.active && (!airlink.fullscreen || airlink.reveal) &&
                    !(SDL_GetWindowFlags(screen->window) & SDL_WINDOW_MINIMIZED))
                sc_screen_render(screen,false);
        }
        return true;
    }
    if (!airlink.active) return false;
    switch (event->type) {
        case SDL_EVENT_WINDOW_SHOWN:
        case SDL_EVENT_WINDOW_LEAVE_FULLSCREEN:
        case SDL_EVENT_WINDOW_RESTORED:
        case SDL_EVENT_WINDOW_DISPLAY_SCALE_CHANGED:
            airlink_square_window(screen->window);
            sc_screen_render(screen,true);
            break;
        case SDL_EVENT_WINDOW_ENTER_FULLSCREEN:
        case SDL_EVENT_WINDOW_MAXIMIZED:
            sc_screen_render(screen,true);
            break;
        case SDL_EVENT_WINDOW_FOCUS_LOST:
        case SDL_EVENT_WINDOW_MOUSE_LEAVE:
            if (airlink.reveal || airlink.hover || airlink.pressed) {
                airlink.hover=airlink.pressed=0;
                airlink.reveal=false;
                airlink.dirty=true;
                sc_screen_render(screen,false);
            }
            break;
        case SDL_EVENT_MOUSE_MOTION: {
            int x=(int)event->motion.x, y=(int)event->motion.y;
            bool before=airlink.reveal;
            if (airlink.fullscreen) {
                if (y<=3) airlink.reveal=true;
                else if (y>=airlink.title) airlink.reveal=false;
            }
            int hover=airlink_button(x,y);
            if (hover!=airlink.hover || before!=airlink.reveal) {
                airlink.hover=hover;
                airlink.dirty=true;
                sc_screen_render(screen,false);
            }
            return hover!=0;
        }
        case SDL_EVENT_MOUSE_BUTTON_DOWN:
        case SDL_EVENT_MOUSE_BUTTON_UP: {
            if (event->button.button!=SDL_BUTTON_LEFT) break;
            int hit=airlink_button((int)event->button.x,(int)event->button.y);
            bool down=event->type==SDL_EVENT_MOUSE_BUTTON_DOWN;
            if (!hit && !airlink.pressed) break;
            bool click=!down && hit && hit==airlink.pressed;
            airlink.pressed=down ? hit : 0;
            airlink.hover=hit;
            airlink.dirty=true;
            sc_screen_render(screen,false);
            if (click) {
                if (hit==1) SDL_MinimizeWindow(screen->window);
                else if (hit==2) {
                    if (airlink.fullscreen) SDL_SetWindowFullscreen(screen->window,false);
                    else if (airlink.maximized) SDL_RestoreWindow(screen->window);
                    else SDL_MaximizeWindow(screen->window);
                } else {
                    SDL_Event quit={0}; quit.type=SDL_EVENT_QUIT;
                    SDL_PushEvent(&quit);
                }
            }
            return true;
        }
    }
    return false;
}
