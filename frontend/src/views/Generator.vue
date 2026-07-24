<template>
  <n-notification-provider>
  <div class="flex gap-4 bg-blue-50 flex-1 p-4">
    <n-card title="Options" class="flex-1" content-class="flex flex-col gap-6">
      <div class="grid grid-cols-3 gap-4">
        <div>
          <label for="machine" class="block text-xs font-bold text-gray-800">Machine</label>
          <n-select id="machine" class="mt-1" v-model:value="selectedMachine" :options="machines" />
        </div>
        <div class="col-span-2">
          <label for="model" class="block text-xs font-bold text-gray-800">Model</label>
          <n-input id="model" class="mt-1" v-model:value="model" type="text" placeholder="E.g 080000-060429-B-v0" />
        </div>
      </div>
      <div class="grid grid-cols-3 gap-4">
        <div>
          <label for="input-mode" class="block text-xs font-bold text-gray-800">Input Mode</label>
          <n-select id="input-mode" class="mt-1" v-model:value="inputMode" :options="inputModeOptions" />
        </div>
        <div>
          <label for="side-ab" class="block text-xs font-bold text-gray-800">TOP/BOT</label>
          <n-select id="side-ab" class="mt-1" v-model:value="sideAB" :options="sideABOptions" />
        </div>
        <div>
          <label for="lane" class="block text-xs font-bold text-gray-800">Lane</label>
          <n-select id="lane" class="mt-1" v-model:value="lane" :options="laneOptions" />
        </div>
      </div>
      <div>
        <label for="sn" class="block text-xs font-bold text-gray-800">Serial Number</label>
        <n-input id="sn" class="mt-1" type="text" v-model:value="SN" placeholder="E.g YJM262408014A00001, YJM262408014A00002"/>
      </div>
      <div class="grid grid-cols-3 gap-4">
        <div>
          <label for="lot-size" class="block text-xs font-bold text-gray-800">Lot Size</label>
          <n-input-number min="1" id="lot-size" class="mt-1" v-model:value="lotSize"/>
        </div>
        <div>
          <label for="pcs-per-board" class="block text-xs font-bold text-gray-800">PCs per Board</label>
          <n-input-number min="1" id="pcs-per-board" class="mt-1" v-model:value="pcsPerBoard"/>
        </div>
        <div>
          <label for="line" class="block text-xs font-bold text-gray-800">Line</label>
          <n-select id="line" class="mt-1" v-model:value="line" :options="lines" />
        </div>
      </div>
      <n-divider />
      <div class="flex justify-end gap-2">
        <n-button type="tertiary" class="min-w-24">Clear</n-button>
        <n-button type="primary" class="min-w-24" @click="generate">Generate</n-button>
      </div>

    </n-card>
    <n-card title="Information" class="max-w-xs">
      
    </n-card>
  </div>
  </n-notification-provider>
  </template>

<script setup>
import { NCard, NButton, NSelect, NInput, NInputNumber, NDivider, NNotificationProvider, useNotification } from 'naive-ui';
import { ref } from 'vue';
import { machines, inputModeOptions, sideABOptions, laneOptions, lines } from '../config/const';
import { GenerateFileContent } from '../../bindings/aoi/services/filehandler';
import { Start } from '../../bindings/aoi/services/watcher';

const noti = useNotification()
const selectedMachine = ref(machines[0].value)
const model = ref('')
const inputMode = ref(inputModeOptions[0].value)
const sideAB = ref(sideABOptions[0].value)
const lane = ref(laneOptions[0].value)
const SN = ref('')
const lotSize = ref(1)
const pcsPerBoard = ref(1)
const line = ref('SMTVG01')

const generate = async () => {
  const obj = {
    machine: selectedMachine.value,
    model: model.value,
    inputMode: inputMode.value,
    sideAB: sideAB.value,
    lane: lane.value,
    SN: SN.value,
    lotSize: lotSize.value,
    pcsPerBoard: pcsPerBoard.value,
    line: line.value,
  }
  const content = await GenerateFileContent(obj)
  console.log(content)
  if (!content.success) {
    noti.error({
      title: 'Error',
      content: content.message || 'Failed to generate file content',
      duration: 3000,
    })
  }
  else {
    noti.success({
      title: 'Success',
      content: 'File content generated successfully',
      duration: 3000,
    })
  }
}

const startWatcher = async () => {
  const result = await Start('/home/nguyen/Desktop/src')
  console.log(result)
}

startWatcher()

</script>
