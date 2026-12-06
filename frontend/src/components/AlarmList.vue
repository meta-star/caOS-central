<template>
    <div class="container mx-auto flex items-center flex-col mt-10">
        <header class="text-center pb-10">
            <h1 class="text-5xl font-black">鬧鐘</h1>
        </header>

        <main class="mt-3">
            <label>
                <input v-model="taskItem" type="text" placeholder="新增事項" autofocus ref="addtask"
                    class="bg-gray-200 focus:bg-white border-black border-solid border-2 px-2 py-1 w-full mb-4 hover:bg-white"
                    @keyup.enter="addItem" />
            </label>

            <ul class="max-w-xs ml-8">
                <li v-for="(item, index) in items" :key="index" class="ml-5 my-4 flex items-center justify-end">
                    <span v-if="!item.edit"
                        class="truncate px-2 py-1 mr-2 max-w-20 border-transparent border-solid border-2 hover:border-black"
                        :class="{ 'bg-orange-300': isError && item.title === taskItem }"
                        @click="enableEdit(index)">{{ item.title }}</span>
                    <input v-else type="text" v-model="item.title" ref="task" @keyup.enter="disableEdit(index)"
                        @blur="disableEdit(index)"
                        class="px-2 py-1 mr-2 w-20 border-black border-transparent focus:border-black border-solid border-2 focus:bg-white" />
                    <span class="mr-2">
                        <TimePick v-model:hour="item.hour" v-model:minute="item.minute" v-model:apm="item.apm" />
                    </span>
                    <button class="px-2 py-1 mr-2" @click="removeItem(index)">
                        <trash-icon class="w-10 h-10 hover:text-blue-200" />
                    </button>
                </li>
            </ul>

            <p class="error px-2 py-1 rounded" v-if="isError">☝This task already exists.</p>
        </main>
    </div>
</template>

<script setup lang="ts">
import { ref } from "vue";
import { TrashIcon } from "@heroicons/vue/24/outline";
import TimePick from "./TimePick.vue";

const items = ref([
    { title: "test", hour: "12", minute: "0", apm: "am", edit: false },
]);
const taskItem = ref("");
const isError = ref(false);
const addtask = ref<HTMLInputElement | null>(null);
const task = ref<HTMLInputElement[]>([]);

function itemExist(value: string) {
    return items.value.some((item) => item.title === value);
}

function addItem() {
    const value = taskItem.value;
    if (value === "") return;

    if (itemExist(value)) {
        isError.value = true;
        return;
    }

    isError.value = false;
    items.value.push({ title: value, hour: "12", minute: "0", apm: "am", edit: false });
    taskItem.value = "";
}

function removeItem(index: number) {
    items.value.splice(index, 1);
    addtask.value?.focus();
}

function enableEdit(index: number) {
    items.value[index].edit = true;
}

function disableEdit(index: number) {
    items.value[index].edit = false;
}
</script>
