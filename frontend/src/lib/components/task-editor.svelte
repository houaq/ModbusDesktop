<script>
  import * as Dialog from "$lib/components/ui/dialog/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import * as Select from "$lib/components/ui/select/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { Label } from "$lib/components/ui/label/index.js";
  import { onMount } from "svelte";

  // 定义协议类型
  const protocolOptions = [
    { value: "RTU", label: "RTU" },
    { value: "TCP", label: "TCP" },
    { value: "RTU_OVER_TCP", label: "RTU over TCP" },
    { value: "RTU_OVER_UDP", label: "RTU over UDP" }
  ];

  let serialDevices = [
    { value: "COM1", label: "COM1" }
  ];

  // 定义串口参数选项
  const baudRateOptions = [
    { value: 2400, label: "2400" },
    { value: 4800, label: "4800" },
    { value: 9600, label: "9600" },
    { value: 19200, label: "19200" },
    { value: 38400, label: "38400" },
    { value: 57600, label: "57600" },
    { value: 115200, label: "115200" }
  ];

  const dataBitsOptions = [
    { value: 7, label: "7" },
    { value: 8, label: "8" }
  ];

  const parityOptions = [
    { value: "N", label: "None" },
    { value: "E", label: "Even" },
    { value: "O", label: "Odd" }
  ];

  const stopBitsOptions = [
    { value: 1, label: "1" },
    { value: 2, label: "2" }
  ];

  // 对话框状态
  let open = $state(false);
  let { onsave } = $props();
  let formData = $state({});

  // 获取串口设备列表
  async function getSerialDevices() {
    try {
      // 调用Go后端接口获取串口设备列表
      const devices = await window.go.main.App.GetSerialPorts();
      if (devices && devices.length > 0) {
        // 将Go返回的设备列表转换为前端需要的格式
        serialDevices = devices.map(device => ({
          value: device,
          label: device
        }));
        // 如果有设备且当前未选择，则默认选择第一个
        if (!formData.address && serialDevices.length > 0) {
          formData.address = serialDevices[0].value;
        }
      } else {
        serialDevices = [];
      }
    } catch (error) {
      console.error("获取串口设备列表失败:", error);
      serialDevices = [];
    }
  }

  // 组件挂载时获取串口设备列表
  onMount(() => {
    getSerialDevices();
  });

  // 处理表单提交
  function handleSubmit() {
    console.log("提交表单数据:", formData);
    // TODO: Validate form data
    if (onsave) {
      onsave(formData);
    }
    open = false;
  }

  // 处理取消
  function handleCancel() {
    open = false;
  }

  // 导出打开对话框的方法
  export function showDialog(task) {
    formData = {...task};
    open = true;
  }
</script>

<Dialog.Root bind:open>
  <Dialog.Content class="sm:max-w-[500px]">
    <Dialog.Header>
      <Dialog.Title>Task Editor</Dialog.Title>
      <Dialog.Description>
        Configure Modbus Task Parameters
      </Dialog.Description>
    </Dialog.Header>

    <div class="grid gap-4 py-4">
      <!-- 协议选择 -->
      <div class="grid grid-cols-4 items-center gap-4">
        <Label for="protocol" class="text-right">Protocol</Label>
        <div class="col-span-3">
          <Select.Root type="single" bind:value={formData.protocol}>
            <Select.Trigger id="protocol" class="w-full">
              { formData.protocol ? formData.protocol : "Select Protocol" }
            </Select.Trigger>
            <Select.Content>
              {#each protocolOptions as option}
                <Select.Item value={option.value}>{option.label}</Select.Item>
              {/each}
            </Select.Content>
          </Select.Root>
        </div>
      </div>

      <!-- 地址/设备 -->
      <div class="grid grid-cols-4 items-center gap-4">
        <Label for="address" class="text-right">
          {formData.protocol === "RTU" ? "Serial Device" : "Server Address"}
        </Label>
        <div class="col-span-3">
          {#if formData.protocol === "RTU"}
            <Select.Root type="single" bind:value={formData.address}>
              <Select.Trigger id="address" class="w-full">
                { formData.address ? formData.address : "Select Serial Device" }
              </Select.Trigger>
              <Select.Content>
                {#each serialDevices as device}
                  <Select.Item value={device.value}>{device.label}</Select.Item>
                {/each}
              </Select.Content>
            </Select.Root>
          {:else}
            <Input 
              id="address" 
              type="text" 
              placeholder="e.g. 192.168.1.100" 
              bind:value={formData.address}
            />
          {/if}
        </div>
      </div>

      <!-- 网络端口 -->
      {#if formData.protocol !== "RTU"}
        <div class="grid grid-cols-4 items-center gap-4">
          <Label for="port" class="text-right">Network Port</Label>
          <div class="col-span-3">
            <Input 
              id="port" 
              type="number" 
              placeholder="e.g. 502" 
              bind:value={formData.port}
            />
          </div>
        </div>
      {/if}

      <!-- 串口参数 -->
      {#if formData.protocol === "RTU"}
        <div class="grid grid-cols-4 items-center gap-4">
          <Label for="baudRate" class="text-right">Baud Rate</Label>
          <div class="col-span-3">
            <Select.Root type="single" bind:value={formData.baudRate}>
              <Select.Trigger id="baudRate" class="w-full">
                {formData.baudRate > 0 ? formData.baudRate : "Select Baud Rate"}
              </Select.Trigger>
              <Select.Content>
                {#each baudRateOptions as option}
                  <Select.Item value={option.value}>{option.label}</Select.Item>
                {/each}
              </Select.Content>
            </Select.Root>
          </div>
        </div>

        <div class="grid grid-cols-4 items-center gap-4">
          <Label for="dataBits" class="text-right">数据位</Label>
          <div class="col-span-3">
            <Select.Root type="single" bind:value={formData.dataBits}>
              <Select.Trigger id="dataBits" class="w-full">
                {formData.dataBits > 0 ? formData.dataBits : "Select Data Bits"}
              </Select.Trigger>
              <Select.Content>
                {#each dataBitsOptions as option}
                  <Select.Item value={option.value}>{option.label}</Select.Item>
                {/each}
              </Select.Content>
            </Select.Root>
          </div>
        </div>

        <div class="grid grid-cols-4 items-center gap-4">
          <Label for="parity" class="text-right">校验位</Label>
          <div class="col-span-3">
            <Select.Root type="single" bind:value={formData.parity}>
              <Select.Trigger id="parity" class="w-full">
                {formData.parity ? formData.parity : "Select Parity"}
              </Select.Trigger>
              <Select.Content>
                {#each parityOptions as option}
                  <Select.Item value={option.value}>{option.label}</Select.Item>
                {/each}
              </Select.Content>
            </Select.Root>
          </div>
        </div>

        <div class="grid grid-cols-4 items-center gap-4">
          <Label for="stopBits" class="text-right">停止位</Label>
          <div class="col-span-3">
            <Select.Root type="single" bind:value={formData.stopBits}>
              <Select.Trigger id="stopBits" class="w-full">
                {formData.stopBits > 0 ? formData.stopBits : "Select Stop Bits"}
              </Select.Trigger>
              <Select.Content>
                {#each stopBitsOptions as option}
                  <Select.Item value={option.value}>{option.label}</Select.Item>
                {/each}
              </Select.Content>
            </Select.Root>
          </div>
        </div>
      {/if}
    </div>

    <Dialog.Footer>
      <Button variant="outline" onclick={ handleCancel }>Cancel</Button>
      <Button onclick={handleSubmit}>OK</Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>