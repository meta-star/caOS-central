import {defineStore} from "pinia";
import {ref} from "vue";

export const useFlashStore = defineStore("flash", () => {
  const data = ref<any>(null);

  const getData = () => {
    const {value: dataValue} = data;
    data.value = null;
    return dataValue;
  };

  const setData = (value: any) => {
    data.value = value;
  };

  return {
    getData,
    setData,
  };
});
