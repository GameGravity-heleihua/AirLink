/* AirLink 对 scrcpy 5.1 的扩展。在手机安装版中，播放器只接收本机主程序传入的视频与音频。
 * 外部网络由 Go 接收器负责。此分支不启动调试服务、执行设备命令或开启反向控制。 */
static sc_socket
airlink_pipe(uint16_t port, uint8_t kind, const char *ticket) {
    sc_socket sd = net_socket();
    if (sd == SC_SOCKET_NONE) {
        return SC_SOCKET_NONE;
    }
    uint8_t hello[33];
    hello[0] = kind;
    memcpy(hello + 1, ticket, 32);
    if (!net_connect(sd, IPV4_LOCALHOST, port)
            || net_send_all(sd, hello, sizeof(hello)) != sizeof(hello)) {
        net_close(sd);
        return SC_SOCKET_NONE;
    }
    net_set_tcp_nodelay(sd, true);
    return sd;
}

static int
airlink_render(struct sc_server *server, const char *port_env) {
    const char *ticket = getenv("AIRLINK_RENDER_TICKET");
    char *end = NULL;
    unsigned long port = strtoul(port_env, &end, 10);
    if (!ticket || strlen(ticket) != 32 || !end || *end ||
            port < 1024 || port > 65535 || server->params.control ||
            !server->params.video) {
        goto fail;
    }
    server->serial = strdup("AirLink");
    if (!server->serial) {
        goto fail;
    }
    server->video_socket = airlink_pipe((uint16_t) port, 1, ticket);
    if (server->video_socket == SC_SOCKET_NONE) {
        goto fail;
    }
    if (server->params.audio) {
        server->audio_socket = airlink_pipe((uint16_t) port, 2, ticket);
        if (server->audio_socket == SC_SOCKET_NONE) {
            goto fail;
        }
    }
    strcpy(server->info.device_name, "AirLink");
    server->cbs->on_connected(server, server->cbs_userdata);
    sc_mutex_lock(&server->mutex);
    while (!server->stopped) {
        sc_cond_wait(&server->cond_stopped, &server->mutex);
    }
    sc_mutex_unlock(&server->mutex);
    net_interrupt(server->video_socket);
    if (server->audio_socket != SC_SOCKET_NONE) {
        net_interrupt(server->audio_socket);
    }
    return 0;

fail:
    server->cbs->on_connection_failed(server, server->cbs_userdata);
    return -1;
}
