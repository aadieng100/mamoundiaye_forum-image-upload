modal_form_btn=document.getElementById("show-modal")
modal_form_btn2=document.getElementById("show-modal2")
modal_form=document.getElementById("modal-f")
modal_close=document.getElementById("close_modal")

mobilebtn=document.getElementById("onpen-menu")
mobileMenu=document.getElementById("onclick-mobile-btn")
closebtn=document.getElementById("closebtn")
btnmemmu=document.querySelector(".sc-user-info")

modal_form_btn.addEventListener("click", () => {
    console.log("here")
    mobilebtn.style.display="block"
    mobileMenu.style.marginLeft="-100%"
    modal_form.style.display = "flex"
}, false)

modal_form_btn2.addEventListener("click", () => {
    modal_form.style.display = "flex"
}, false)

modal_close.addEventListener("click", () => {
    mobilebtn.style.display="block"

    // mobileMenu.style.display="none"
    // mobileMenu.style.display="hidden"
    mobileMenu.style.marginLeft="-100%"
    modal_form.style.display = "none"
})



mobilebtn.addEventListener("click",()=>{
    mobileMenu.style.display="block"
    mobileMenu.style.visibility="visible"

    btnmemmu.style.visibility="visible"
    btnmemmu.style.display="block"

    mobileMenu.style.marginLeft=0
    mobilebtn.style.display="none"
    mobilebtn.style.display="hidden"
},false)

closebtn.addEventListener("click",()=>{
    mobilebtn.style.display="block"
    mobilebtn.style.visibility="visible"
    // mobileMenu.style.display="none"
    // mobileMenu.style.display="hidden"
    mobileMenu.style.marginLeft="-100%"
})

// document.addEventListener("click", () => {
//     if (modal_form){
//         console.log("close")
//         modal_form.style.display = "none"
//     }
// })

