/* AirLink 修改：仅在用户选择 NVIDIA 时优先枚举 NVIDIA 适配器。
         * 未安装该厂商的设备时沿用 SDL 的默认适配器。 */
        const char *requested = SDL_getenv("AIRLINK_D3D11_VENDOR");
        if (requested && SDL_strcmp(requested, "nvidia") == 0) {
            for (UINT number = 0; number < 32; ++number) {
                IDXGIAdapter *candidate = NULL;
                DXGI_ADAPTER_DESC desc;
                if (FAILED(IDXGIFactory2_EnumAdapters(data->dxgiFactory, number, &candidate))) {
                    break;
                }
                if (SUCCEEDED(IDXGIAdapter_GetDesc(candidate, &desc)) &&
                        desc.VendorId == 0x10de && desc.DedicatedVideoMemory > 0) {
                    dxgiAdapter = candidate;
                    break;
                }
                IDXGIAdapter_Release(candidate);
            }
        }
        result = dxgiAdapter ? S_OK : IDXGIFactory2_EnumAdapters(data->dxgiFactory, 0, &dxgiAdapter);
