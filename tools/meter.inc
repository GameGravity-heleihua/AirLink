/* AirLink 修改：只统计接收的媒体负载量，不输出包内容或手机标识。 */
            airlink_bytes += (uint64_t) packet->size;
            sc_tick airlink_now = sc_tick_now();
            sc_tick airlink_dt = airlink_now - airlink_mark;
            if (airlink_dt >= SC_TICK_FREQ) {
                uint64_t bps = airlink_bytes * UINT64_C(8) * SC_TICK_FREQ / airlink_dt;
                LOGI("AirLink bps %s %" PRIu64,
                     codec_type == AVMEDIA_TYPE_VIDEO ? "v" : "a", bps);
                airlink_bytes = 0;
                airlink_mark = airlink_now;
            }
