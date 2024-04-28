// ==UserScript==
// @id             iitc-plugin-fixed-zoom@Nexis
// @name           IITC plugin: Fixed Zoom
// @category       Info
// @version        2.4.1.20170323.172100
// @namespace      https://github.com/jonatkins/ingress-intel-total-conversion
// @updateURL      http://nexis.in/iitc/iitc-plugin-fixed-zoom.user.js
// @downloadURL    http://nexis.in/iitc/iitc-plugin-fixed-zoom.user.js
// @description    [jonatkins-test-2017-03-23-172100] Manual control of zoom/
// @include        https://www.ingress.com/intel*
// @include        http://www.ingress.com/intel*
// @include        *://*.ingress.com/intel*
// @include        *://*.ingress.com/mission/*
// @match          *://*.ingress.com/intel*
// @match          *://*.ingress.com/mission/*
// @grant          none
// ==/UserScript==

//CHANGELOG
/*
  [2.4.1.20170323.172100]
  * changed userscript matching URLS
  * changed menu options order 
*/

function wrapper(plugin_info) {
// ensure plugin framework is there, even if iitc is not yet loaded
if(typeof window.plugin !== 'function') window.plugin = function() {};

//PLUGIN AUTHORS: writing a plugin outside of the IITC build environment? if so, delete these lines!!
//(leaving them in place might break the 'About IITC' page or break update checks)
plugin_info.buildName = 'jonatkins-test';
plugin_info.dateTimeVersion = '20170323.172100';
plugin_info.pluginId = 'map-fixed-zoom';
//END PLUGIN AUTHORS NOTE

// PLUGIN START ////////////////////////////////////////////////////////

// use own namespace for plugin
window.plugin.fixedZoom = function() {};

window.plugin.fixedZoom.getDataZoomForMapZoom = window.getDataZoomForMapZoom;

    window.plugin.fixedZoom.setupCSS = function() {
        $('<style>').prop('type', 'text/css').html(''
            + '#fixed_zoom_level_select {'
            + ' position: absolute;'
            + ' top: 5px;'
            + ' left:360px;'
            + ' z-index: 2500;'
            + ' font-size:11px;'
            + ' font-family: "coda",arial,helvetica,sans-serif;'
            + ' background-color:#0E3C46;'
            + ' color:#ffce00;'
            + '}\n').appendTo('head');
  };

    window.plugin.fixedZoom.setupSmartCSS = function() {
        $('<style>').prop('type', 'text/css').html(''
            + '#fixed_zoom_level_select {'
            + ' top: 0px !important;'
            + ' right: 0px;'
            + ' left: auto !important;'
            + ' margin-right: 0;'
            + '}\n').appendTo('head');
    };

window.plugin.fixedZoom.changeLevel = function()
{
    var myselect = document.getElementById("fixed_zoom_level_select");
    var level = myselect.options[myselect.selectedIndex].value;
    window.plugin.fixedZoom.minLevel = level;
    window.getDataZoomForMapZoom = level<0 ? 
    function(zoom) 
    {
      return window.plugin.fixedZoom.getDataZoomForMapZoom(zoom);
    } : 
    function() 
    {
      return window.plugin.fixedZoom.minLevel;
    }
    window.mapDataRequest.start(); 
};

var setup =  function() {
  window.plugin.fixedZoom.setupCSS();
  if (window.isSmartphone()) {
    window.plugin.fixedZoom.setupSmartCSS();
  }
  possibleZoomLevels = [];
    //0   200000, 
    //1   200000, 
    //2   200000, 
    //3   200000, 
    //4   200000, 
    //5   60000, 
    //6   60000, 
    //7   10000, 
    //8   5000, 
    //9   2500, 
    //10  2500, 
    //11  800, 
    //12  300, 
    //13  0, //All Lonks
    //14  0  //All Lonks
    // >14 - All portals
  $('body').append('\
  <select onchange="window.plugin.fixedZoom.changeLevel()" id="fixed_zoom_level_select">\
  <option value=-1>Default Zoom</option>\
  <option value=17>All Portals</option>\
  <option value=14>All Links</option>\
  <option value=12>300m+ Links</option>\
  <option value=11>800m+ Links</option>\
  <option value=10>2.5km+ Links</option>\
  <option value=8>5km+ Links</option>\
  <option value=7>10km+ Links</option>\
  <option value=6>60km+ Links</option>\
  <option value=4>200km+ Links</option>\
  </select>');
  var myselect = document.getElementById("fixed_zoom_level_select");
  myselect.options.selectedIndex = 0;
};

// PLUGIN END //////////////////////////////////////////////////////////

setup.info = plugin_info; //add the script info data to the function as a property
if(!window.bootPlugins) window.bootPlugins = [];
window.bootPlugins.push(setup);
// if IITC has already booted, immediately run the 'setup' function
if(window.iitcLoaded && typeof setup === 'function') setup();
} // wrapper end
// inject code into site context
var script = document.createElement('script');
var info = {};
if (typeof GM_info !== 'undefined' && GM_info && GM_info.script) info.script = { version: GM_info.script.version, name: GM_info.script.name, description: GM_info.script.description };
script.appendChild(document.createTextNode('('+ wrapper +')('+JSON.stringify(info)+');'));
(document.body || document.head || document.documentElement).appendChild(script);