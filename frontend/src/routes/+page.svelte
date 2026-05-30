<script>
  import { Button } from "$lib/components/ui/button/index.js";
  import Landing from "$lib/components/landing.svelte";
  import TaskEditor from "$lib/components/task-editor.svelte";

  import { store } from "$lib/shared.svelte.js";
  let currentTask = $store.task;

  // 任务编辑器组件引用
  let taskEditor;

  // 打开新建任务对话框
  function openNewTaskDialog() {
    currentTask = {
      protocol: "RTU",
      address: "",
      port: 1502,
      baudRate: 19200,
      dataBits: 8,
      parity: "N",
      stopBits: 1,
      slaveId: 1,
    };
    if (taskEditor) {
      taskEditor.showDialog(currentTask);
    }
  }

  function saveTask(task) {
    console.log(task);
    $store.task = task;
  }
</script>

{#if $store.task }
  <h1>Welcome, {$store.task.address}!</h1>
{:else}
  <Landing onnewtask={openNewTaskDialog} />
{/if}

<!-- 任务编辑器组件 -->
<TaskEditor bind:this={taskEditor} onsave={saveTask} />
