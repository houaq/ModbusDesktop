<script>
  import { Button } from "$lib/components/ui/button/index.js";
  import * as Card from "$lib/components/ui/card/index.js";
  import FolderOpenIcon from "@lucide/svelte/icons/folder-open";
  import FilePlusIcon from "@lucide/svelte/icons/file-plus";

  let { onnewtask } = $props();

  // 打开已有任务
  function openExistingTask() {
    // TODO: 实现打开已有任务的逻辑
    console.log("打开已有任务");
  }
</script>

<div class="flex flex-col justify-center items-center h-screen">
  <h1 class="text-3xl font-bold p-4 mb-4">Welcome to ModbusDesktop!</h1>
  <p class="text-lg text-gray-500 mb-4">
    A cross-platform desktop application for Modbus works.
  </p>
  <div class="p-4">
    <Button class="w-48 mr-1" onclick={onnewtask}>
      <FilePlusIcon class="mr-2" />
      New task
    </Button>
    <Button variant="outline" class="w-48" onclick={openExistingTask}>
      <FolderOpenIcon class="mr-2" />
      Open task
    </Button>
  </div>
</div>
