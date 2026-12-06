<template>
    <div>
        <div class="flex-start flex-col">
            <button class="my-3 whitespace-nowrap hover:bg-gray-200 text-black font-bold py-2 px-4 rounded"
                @click="back">
                &lt; Back
            </button>
        </div>
        <div class="flex items-center content-center w-full align-middle" style="height: 100vh">
            <div class="flex justify-center w-full">
                <Clock />
            </div>
        </div>
        <AlarmList />
    </div>
</template>

<script setup lang="ts">
import { useRouter } from "vue-router";
import Clock from "../components/Clock.vue";
import AlarmList from "../components/AlarmList.vue";

const router = useRouter();

function back() {
    if (window.history.length) router.back();
    else router.replace("/");
}
</script>
