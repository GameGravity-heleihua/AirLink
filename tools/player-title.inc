/* 用 Windows 字体绘制一条独立的标题纹理。只在文字、悬停或尺寸改变时重建，
 * 不回读视频画面。实际分辨率来自 AVFrame，帧率来自 scrcpy 同一秒的渲染计数。 */
static void
airlink_draw_label(HDC dc, int left, int right, const WCHAR *text, COLORREF fg) {
    if (left >= right) return;
    RECT r = {left,0,right,airlink.title};
    SetTextColor(dc,fg);
    DrawTextW(dc,text,-1,&r,DT_NOPREFIX|DT_SINGLELINE|DT_VCENTER|DT_END_ELLIPSIS);
}

static HFONT
airlink_font(const WCHAR *face, int size, int weight) {
    return CreateFontW(-size,0,0,0,weight,FALSE,FALSE,FALSE,DEFAULT_CHARSET,
        OUT_DEFAULT_PRECIS,CLIP_DEFAULT_PRECIS,CLEARTYPE_QUALITY,DEFAULT_PITCH,face);
}

static int
airlink_text_width(HDC dc, const WCHAR *text) {
    SIZE measured={0};
    GetTextExtentPoint32W(dc,text,lstrlenW(text),&measured);
    return measured.cx;
}

static void
airlink_destroy_bar(void) {
    if (airlink.texture) SDL_DestroyTexture(airlink.texture);
    if (airlink.mark) DestroyIcon(airlink.mark);
    airlink.texture=NULL;
    airlink.mark=NULL;
}

// 与首页共用图标、字标和副标题。根据真实可用宽度依次显示图标、名称、说明。
// 保持两项读数完整，品牌区只使用它们左侧的空间。
static void
airlink_draw_brand(HDC dc, int limit, int gap, int icon_size, HFONT name, int width) {
    int h=airlink.title;
    if (limit<gap+icon_size) return;
    if (!airlink.mark || airlink.mark_size!=icon_size) {
        if (airlink.mark) DestroyIcon(airlink.mark);
        airlink.mark=(HICON)LoadImageW(GetModuleHandleW(NULL),MAKEINTRESOURCEW(1),
            IMAGE_ICON,icon_size,icon_size,LR_DEFAULTCOLOR);
        airlink.mark_size=icon_size;
    }
    int left=gap;
    if (airlink.mark) {
        DrawIconEx(dc,left,(h-icon_size)/2,airlink.mark,icon_size,icon_size,0,NULL,DI_NORMAL);
        left+=icon_size+MAX(4,h/5);
    }
    if (!name) return;
    HGDIOBJ old=SelectObject(dc,name);
    if (left+width<=limit) {
        airlink_draw_label(dc,left,limit,AIRLINK_NAME,
            airlink.night ? RGB(242,246,255) : RGB(20,32,59));
        int label_gap=MIN(gap,MAX(5,h/4));
        int split=left+width+label_gap;
        HFONT tag=airlink_font(AIRLINK_TEXT_FONT,MulDiv(14,h,34),FW_MEDIUM);
        if (tag) {
            SelectObject(dc,tag);
            int text_x=split+label_gap+1;
            if (text_x+airlink_text_width(dc,AIRLINK_SUBTITLE)<=limit) {
                SetDCBrushColor(dc,airlink.night ? RGB(73,86,109) : RGB(198,211,231));
                RECT line={split,h*3/10,split+1,h*7/10};
                FillRect(dc,&line,GetStockObject(DC_BRUSH));
                airlink_draw_label(dc,text_x,limit,AIRLINK_SUBTITLE,
                    airlink.night ? RGB(193,207,228) : RGB(52,69,97));
            }
            SelectObject(dc,old);
            DeleteObject(tag);
        }
    }
    SelectObject(dc,old);
}

static void
airlink_title_pixels(HDC dc, const WCHAR *size, const WCHAR *fps) {
    int w = airlink.width, h = airlink.title, step = airlink.step;
    int end = w - 3*step;
    int gap = MAX(3, MIN(h/3,end/36));
    int icon_size=MulDiv(w<11*h ? 20 : 24,h,34);
    HBRUSH brush = GetStockObject(DC_BRUSH);
    bool night = airlink.night;
    SetDCBrushColor(dc,night ? RGB(13,20,36) : RGB(245,248,255));
    RECT row = {0,0,w,h};
    FillRect(dc,&row,brush);
    SetBkMode(dc,TRANSPARENT);
    HFONT font = NULL;
    HGDIOBJ previous = NULL;
    int group = 0, dim = 0;
    int name_px=MulDiv(icon_size,AIRLINK_WORDMARK_PX,AIRLINK_MARK_PX);
    HFONT name=airlink_font(AIRLINK_WORDMARK_FONT,name_px,FW_BOLD);
    int name_width=0;
    if (name) {
        HGDIOBJ old=SelectObject(dc,name);
        name_width=airlink_text_width(dc,AIRLINK_NAME);
        SelectObject(dc,old);
    }
    int logo_room=icon_size+2*gap;
    if (w>=10*h && name) logo_room+=MAX(4,h/5)+name_width;
    int available=end-gap-logo_room;
    // 在字号或单位间距变化的临界宽度，先保留完整字标，再按余量放大数字。

    int max_px=MulDiv(w<12*h ? 15 : 17,h,34);
    int min_px=MAX(10,MulDiv(12,h,34));
    for (int px=max_px;px>=min_px;--px) {
        font=airlink_font(AIRLINK_WORDMARK_FONT,px,FW_SEMIBOLD);
        previous=font ? SelectObject(dc,font) : NULL;
        dim=airlink_text_width(dc,size);
        int rate=MAX(airlink_text_width(dc,L"888 fps"),airlink_text_width(dc,fps));
        group=dim+2*gap+rate;
        if (!font || group<=available || px==min_px) break;
        SelectObject(dc,previous);
        DeleteObject(font);
    }
    int x=MAX(gap,MIN(MAX(logo_room,(w-group)/2),end-group-gap));
    airlink_draw_brand(dc,x-gap,gap,icon_size,name,name_width);
    if (name) DeleteObject(name);
    airlink_draw_label(dc,x,MIN(end,x+dim+2),size,night ? RGB(239,244,255) : RGB(20,32,59));
    int divider=x+dim+gap;
    SetDCBrushColor(dc,night ? RGB(67,78,96) : RGB(198,211,231));
    RECT sep={divider,h/3,divider+1,h-h/3};
    FillRect(dc,&sep,brush);
    airlink_draw_label(dc,divider+gap,end,fps,night ? RGB(91,232,195) : RGB(0,112,91));
    if (font) {SelectObject(dc,previous);DeleteObject(font);}
    HPEN pen = CreatePen(PS_SOLID,MAX(1,h/22),night ? RGB(231,238,251) : RGB(52,69,97));
    for (int i=1;i<=3;++i) {
        int left = end+(i-1)*step, cx = left+step/2, cy = h/2;
        int k = MAX(3,h/7);
        if (airlink.hover==i) {
            COLORREF shade = i==3 ? RGB(206,46,70) : night ?
                (airlink.pressed==i ? RGB(61,79,103) : RGB(44,58,80)) :
                (airlink.pressed==i ? RGB(198,215,240) : RGB(222,233,250));
            SetDCBrushColor(dc,shade);
            RECT area = {left,0,left+step,h};
            FillRect(dc,&area,brush);
        }
        SelectObject(dc,airlink.hover==3 && i==3 ? GetStockObject(WHITE_PEN) :
            pen ? (HGDIOBJ)pen : GetStockObject(night ? WHITE_PEN : BLACK_PEN));
        SelectObject(dc,GetStockObject(NULL_BRUSH));
        if (i==1) {
            MoveToEx(dc,cx-k-1,cy,NULL); LineTo(dc,cx+k+2,cy);
        } else if (i==2) {
            if (airlink.maximized || airlink.fullscreen) {
                MoveToEx(dc,cx-k+2,cy-k,NULL); LineTo(dc,cx-k+2,cy-k-2);
                LineTo(dc,cx+k+2,cy-k-2); LineTo(dc,cx+k+2,cy+k-2);
                LineTo(dc,cx+k,cy+k-2);
            }
            Rectangle(dc,cx-k,cy-k,cx+k+1,cy+k+1);
        } else {
            MoveToEx(dc,cx-k,cy-k,NULL);LineTo(dc,cx+k+1,cy+k+1);
            MoveToEx(dc,cx-k,cy+k,NULL);LineTo(dc,cx+k+1,cy-k-1);
        }
    }
    SelectObject(dc,GetStockObject(NULL_PEN));
    if (pen) DeleteObject(pen);
}

static bool
airlink_update_bar(struct sc_screen *screen) {
    WCHAR size[32],rate[32];
    swprintf(size,32,airlink.width<12*airlink.title ? L"%u×%u" : L"%u × %u",airlink.video_w,airlink.video_h);
    if (airlink.fps<0) {
        lstrcpyW(rate,L"— fps");
    } else {
        swprintf(rate,32,L"%d fps",airlink.fps);
    }
    int w = airlink.width, h = airlink.title;
    if (w<=0 || h<=0) return false;
    if (!airlink.texture || airlink.texture_w!=w || airlink.texture_h!=h) {
        if (airlink.texture) SDL_DestroyTexture(airlink.texture);
        airlink.texture = SDL_CreateTexture(screen->renderer,SDL_PIXELFORMAT_ARGB8888,
            SDL_TEXTUREACCESS_STATIC,w,h);
        if (!airlink.texture) return false;
        SDL_SetTextureBlendMode(airlink.texture,SDL_BLENDMODE_NONE);
        airlink.texture_w=w;
        airlink.texture_h=h;
    }
    BITMAPINFO info = {0};
    info.bmiHeader.biSize=sizeof(BITMAPINFOHEADER);
    info.bmiHeader.biWidth=w;
    info.bmiHeader.biHeight=-h;
    info.bmiHeader.biPlanes=1;
    info.bmiHeader.biBitCount=32;
    info.bmiHeader.biCompression=BI_RGB;
    void *pixels=NULL;
    HDC dc = CreateCompatibleDC(NULL);
    if (!dc) return false;
    HBITMAP picture = CreateDIBSection(dc,&info,DIB_RGB_COLORS,&pixels,NULL,0);
    bool ok=false;
    if (picture) {
        HGDIOBJ old = SelectObject(dc,picture);
        airlink_title_pixels(dc,size,rate);
        GdiFlush();
        ok = SDL_UpdateTexture(airlink.texture,NULL,pixels,w*4);
        SelectObject(dc,old);
        DeleteObject(picture);
    }
    DeleteDC(dc);
    return ok;
}

// 尺寸变化立即刷新。首个完整采样前使用占位符，静止时 0 fps 也是有效结果。
static void
airlink_publish(struct sc_screen *screen, int fps) {
    unsigned w = screen->frame_size.width, h = screen->frame_size.height;
    if (airlink.video_w==w && airlink.video_h==h && airlink.fps==fps) return;
    airlink.video_w=w; airlink.video_h=h; airlink.fps=fps;
    airlink.dirty=true;
    char caption[256],rate[24];
    if (fps<0) SDL_strlcpy(rate,"—",sizeof(rate));
    else SDL_snprintf(rate,sizeof(rate),"%d",fps);
    SDL_snprintf(caption,sizeof(caption),"%s   ·   %u × %u   ·   %s fps",
                 airlink.name,w,h,rate);
    SDL_SetWindowTitle(screen->window,caption);
}

static void
airlink_draw_frame(struct sc_screen *screen) {
    if (!screen->video || !screen->window_shown) return;
    airlink_publish(screen,airlink.fps);
    if (!airlink.active) return;
    SDL_Renderer *renderer=screen->renderer;
    if (airlink.edge) {
        if (airlink.night) SDL_SetRenderDrawColor(renderer,35,45,60,255);
        else SDL_SetRenderDrawColor(renderer,185,201,225,255);
        SDL_RenderRect(renderer,NULL);
    }
    if (airlink.fullscreen && !airlink.reveal) return;
    if (airlink.dirty && airlink_update_bar(screen)) airlink.dirty=false;
    if (airlink.texture) {
        SDL_FRect dst={0,0,(float)airlink.width,(float)airlink.title};
        SDL_RenderTexture(renderer,airlink.texture,NULL,&dst);
    }
}
