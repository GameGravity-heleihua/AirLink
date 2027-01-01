/* AirLink 修改：从正在提交解码的 D3D11 设备读取适配器信息，不根据用户选项推测。 */
    IDXGIDevice *dxgi = NULL;
    IDXGIAdapter *adapter = NULL;
    static const GUID dxgi_device_iid = {0x54ec77fa,0x1377,0x44e6,{0x8c,0x32,0x88,0xfd,0x5f,0x44,0xc8,0x4c}};
    if (SUCCEEDED(ID3D11Device_QueryInterface(device, &dxgi_device_iid, (void **)&dxgi))) {
        if (SUCCEEDED(IDXGIDevice_GetAdapter(dxgi, &adapter))) {
            DXGI_ADAPTER_DESC description;
            if (SUCCEEDED(IDXGIAdapter_GetDesc(adapter, &description))) {
                char label[512] = {0};
                description.Description[127] = 0;
                if (WideCharToMultiByte(CP_UTF8, 0, description.Description, -1, label,
                                        sizeof(label), NULL, NULL) > 0) {
                    LOGI("AirLink GPU: %s", label);
                }
                if (description.VendorId == 0x10de) {
                    d3d11va->interop.name = "NVIDIA D3D11VA";
                }
            }
            IDXGIAdapter_Release(adapter);
        }
        IDXGIDevice_Release(dxgi);
    }
