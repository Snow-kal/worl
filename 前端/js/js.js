// 获取时间
const displaytime = document.querySelector('.timenow');
const displaydate = document.querySelector('.datenow')

function timechange(date) {
    const hours = date.getHours().toString().padStart(2,'0');
    const minutes = date.getMinutes().toString().padStart(2,'0');


    // 使用模板字符串  ${names}：插入变量值
    return `${hours}  :  ${minutes}`;
}
// 日期显示
function datechange(date){
    const month = (date.getMonth()+1).toString().padStart(2,'0');
    const day = date.getDate().toString().padStart(2,'0');

    return `${month}月${day}日`
}

//更新时间显示
function update(){
    const now = new Date();
    const timestring = timechange(now);
    const datestring = datechange(now);

    displaytime.innerHTML = timestring;
    displaydate.innerHTML = datestring;
    
}
update();

setInterval(update,1000);



//搜索功能
    document.addEventListener('DOMContentLoaded',function(){
        // 常量获取
        const searchsubmit = document.getElementById('searchsubmit');
        const searchinput = document.getElementById('searchinput');
        const tags = document.querySelectorAll('.tag');
        const engineSelect = document.getElementById('engineSelect')
        const historylist = document.getElementById('historylist');
        const back = document.getElementById('back');
        const fire = document.querySelector('.fire')
           // 隐藏历史记录区域
        historylist.style.display = 'none';


        // 储存历史
        // 如果左边的值是假值 则用空数组
        let searchHistory = JSON.parse(localStorage.getItem('searchHistory')) ||[]   
        let nowHistory = searchHistory.length;

        //历史记录显示
        function historydisplay(){
            historylist.innerHTML = "";
            searchHistory.slice().reverse().forEach((item,index) =>{
                const historyitem = document.createElement('div');
                historyitem.className = 'history-item';
                historyitem.textContent = item;

                historylist.appendChild(historyitem);
            })
        }

        fire.addEventListener('click',function(){
            
            // 随机选择标签
            const random = Math.floor(Math.random()*tags.length);
            const randomtag = tags[random];
            //随机文本
            const tagtext = randomtag.textContent;
            searchinput.value = tagtext;
            performSearch();
        });
       

            function updatehistory(){
                if(searchHistory.length ===0){
                    alert('无记录')
                }
                // 返回上一条记录
                nowHistory--;
                searchinput.value = searchHistory[nowHistory]
            };
 
        // 表单提交
        searchsubmit.addEventListener('click',function(e){
            // 避免自动提交
            e.preventDefault();
            // 使用搜索
            performSearch();

        });
        
        // 用回车提交
        searchinput.addEventListener('keypress',function(e){
            if(e.key == 'Enter'){
            e.preventDefault();
            performSearch();
            }
        });
        //标签点击
        tags.forEach(tag => {
            tag.addEventListener('click',function(){
                searchinput.value = this.textContent;
                performSearch();
            });
        });

        //返回按钮点击
        back.addEventListener('click',updatehistory);


        // 搜索引擎
        function performSearch(){
            const txt = searchinput.value.trim();
            if (txt === ''){
                return;
            }
            
            
            //添加至搜索历史
            searchHistory.push(txt);
            localStorage.setItem('searchHistory',JSON.stringify(searchHistory));
            updatehistory();   

            const engine = engineSelect.value;
            let url;
            switch(engine){
                case 'baidu':
                    url = `https://www.baidu.com/s?wd=${encodeURIComponent(txt)}`;
                    break;
                case 'google':
                    url = `https://www.google.com/search?q=${encodeURIComponent(txt)}`;
                    break;
                 case 'bing':
                    url = `https://www.bing.com/search?q=${encodeURIComponent(txt)}`;
                    break;
                    
                    
                    
                }
                // 打开新标签页
                window.open(url,'_blank');
                searchinput.value ='';
                historydisplay();
            }
            

        });
    
    
    
    console.log('感谢你看到现在！')