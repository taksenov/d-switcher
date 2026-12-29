// Menu bar application support: a status item with a small menu, built on
// AppKit. The controller and its menu live as long as the process, so the
// objects are deliberately never released.

#import <Cocoa/Cocoa.h>

#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>
#include <stdio.h>

#include "_cgo_export.h"

@interface DSWController : NSObject {
	NSStatusItem *_statusItem;
	NSMenu *_menu;
	NSMenuItem *_hotkeyItem;
	NSMenuItem *_restoreItem;
	NSMenuItem *_openConfigItem;
	NSString *_configPath;
}

- (id)initWithTitle:(NSString *)title
             hotkey:(NSString *)hotkey
            restore:(BOOL)restore
         configPath:(NSString *)configPath
            tooltip:(NSString *)tooltip;

- (BOOL)isItemVisible;
- (void)applyIcon;
- (void)showIdentifier:(NSString *)identifier;
- (void)flash;
- (void)setHotkeyText:(NSString *)text;
- (void)setRestoreState:(BOOL)enabled;
- (void)setConfigPathText:(NSString *)path;
- (void)setTooltipText:(NSString *)text;

- (void)convertNow:(id)sender;
- (void)reloadConfig:(id)sender;
- (void)openConfig:(id)sender;
- (void)toggleRestore:(id)sender;
- (void)quitNow:(id)sender;

@end

@implementation DSWController

- (id)initWithTitle:(NSString *)title
             hotkey:(NSString *)hotkey
            restore:(BOOL)restore
         configPath:(NSString *)configPath
            tooltip:(NSString *)tooltip {
	self = [super init];
	if (self == nil) {
		return nil;
	}
	_configPath = [configPath copy];

	// The status bar keeps its items, the extra retain guards against an
	// autorelease pool draining the item.
	_statusItem = [[[NSStatusBar systemStatusBar] statusItemWithLength:NSVariableStatusItemLength] retain];
	if (_statusItem == nil) {
		return nil;
	}
	_statusItem.button.toolTip = tooltip;
	[self applyIcon];

	_menu = [[NSMenu alloc] init];
	// The enable state of every item is set explicitly below.
	[_menu setAutoenablesItems:NO];

	NSMenuItem *header = [[NSMenuItem alloc] initWithTitle:title action:nil keyEquivalent:@""];
	header.enabled = NO;
	[_menu addItem:header];

	[_menu addItem:[NSMenuItem separatorItem]];

	NSMenuItem *convert = [[NSMenuItem alloc] initWithTitle:@"Convert selection"
	                                                action:@selector(convertNow:)
	                                         keyEquivalent:@""];
	convert.target = self;
	[_menu addItem:convert];

	[_menu addItem:[NSMenuItem separatorItem]];

	_hotkeyItem = [[NSMenuItem alloc] initWithTitle:hotkey action:nil keyEquivalent:@""];
	_hotkeyItem.enabled = NO;
	[_menu addItem:_hotkeyItem];

	_restoreItem = [[NSMenuItem alloc] initWithTitle:@"Restore clipboard"
	                                         action:@selector(toggleRestore:)
	                                  keyEquivalent:@""];
	_restoreItem.target = self;
	_restoreItem.state = restore ? NSControlStateValueOn : NSControlStateValueOff;
	[_menu addItem:_restoreItem];

	NSMenuItem *reload = [[NSMenuItem alloc] initWithTitle:@"Reload config"
	                                               action:@selector(reloadConfig:)
	                                        keyEquivalent:@""];
	reload.target = self;
	[_menu addItem:reload];

	_openConfigItem = [[NSMenuItem alloc] initWithTitle:@"Open config file"
	                                            action:@selector(openConfig:)
	                                     keyEquivalent:@""];
	_openConfigItem.target = self;
	_openConfigItem.enabled = _configPath.length > 0;
	[_menu addItem:_openConfigItem];

	[_menu addItem:[NSMenuItem separatorItem]];

	NSMenuItem *quit = [[NSMenuItem alloc] initWithTitle:@"Quit d-switcher"
	                                             action:@selector(quitNow:)
	                                      keyEquivalent:@""];
	quit.target = self;
	[_menu addItem:quit];

	_statusItem.menu = _menu;
	return self;
}

- (BOOL)isItemVisible {
	if (_statusItem == nil || _statusItem.button == nil) {
		return NO;
	}
	if ([_statusItem respondsToSelector:@selector(isVisible)]) {
		return _statusItem.isVisible;
	}
	return _statusItem.button.window != nil;
}

// showIdentifier displays an SF Symbol as a template image, so that the icon
// follows the light and the dark menu bar.
- (void)showIdentifier:(NSString *)identifier {
	if (@available(macOS 11.0, *)) {
		NSImage *image = [NSImage imageWithSystemSymbolName:identifier accessibilityDescription:@"d-switcher"];
		if (image != nil) {
			image.template = YES;
			_statusItem.button.image = image;
		}
	}
}

- (void)applyIcon {
	if (@available(macOS 11.0, *)) {
		NSImage *image = [NSImage imageWithSystemSymbolName:@"keyboard" accessibilityDescription:@"d-switcher"];
		if (image != nil) {
			image.template = YES;
			_statusItem.button.image = image;
			return;
		}
	}
	// Older systems have no SF Symbols, a text glyph works just as well.
	_statusItem.button.title = @"⇄";
}

// flash briefly highlights the icon after a conversion attempt.
- (void)flash {
	if (@available(macOS 11.0, *)) {
		NSImage *image = [NSImage imageWithSystemSymbolName:@"keyboard.fill" accessibilityDescription:nil];
		if (image == nil) {
			return;
		}
		image.template = YES;
		_statusItem.button.image = image;
		dispatch_after(dispatch_time(DISPATCH_TIME_NOW, (int64_t)(0.35 * NSEC_PER_SEC)),
		               dispatch_get_main_queue(), ^{
			[self applyIcon];
		});
	}
}

- (void)setHotkeyText:(NSString *)text {
	_hotkeyItem.title = text;
}

- (void)setRestoreState:(BOOL)enabled {
	_restoreItem.state = enabled ? NSControlStateValueOn : NSControlStateValueOff;
}

- (void)setConfigPathText:(NSString *)path {
	_configPath = [path copy];
	_openConfigItem.enabled = _configPath.length > 0;
}

- (void)setTooltipText:(NSString *)text {
	_statusItem.button.toolTip = text;
}

- (void)convertNow:(id)sender {
	dswGoConvert();
}

- (void)reloadConfig:(id)sender {
	dswGoReload();
}

- (void)openConfig:(id)sender {
	dswGoOpenConfig();
}

- (void)toggleRestore:(id)sender {
	BOOL enabled = _restoreItem.state != NSControlStateValueOn;
	_restoreItem.state = enabled ? NSControlStateValueOn : NSControlStateValueOff;
	dswGoRestoreChanged(enabled ? 1 : 0);
}

- (void)quitNow:(id)sender {
	dswGoQuit();
}

@end

static DSWController *g_controller = nil;

int dsw_menubar_run(const char *title, const char *hotkey, int restore, const char *config_path,
                    const char *tooltip, char *errbuf, size_t errlen) {
	@autoreleasepool {
		NSApplication *app = [NSApplication sharedApplication];
		// An accessory application has no Dock icon and no main menu.
		[app setActivationPolicy:NSApplicationActivationPolicyAccessory];

		NSString *titleText = title != NULL ? [NSString stringWithUTF8String:title] : @"d-switcher";
		NSString *hotkeyText = hotkey != NULL ? [NSString stringWithUTF8String:hotkey] : @"";
		NSString *configPath = config_path != NULL ? [NSString stringWithUTF8String:config_path] : @"";
		NSString *tooltipText = tooltip != NULL ? [NSString stringWithUTF8String:tooltip] : @"";

		g_controller = [[DSWController alloc] initWithTitle:titleText
		                                             hotkey:hotkeyText
		                                            restore:restore != 0
		                                         configPath:configPath
		                                            tooltip:tooltipText];
		if (g_controller == nil) {
			if (errbuf != NULL && errlen > 0) {
				snprintf(errbuf, errlen, "cannot create a menu bar item");
			}
			return -1;
		}

		[app finishLaunching];
		[app run];
		g_controller = nil;
	}
	return 0;
}

void dsw_menubar_stop(void) {
	dispatch_async(dispatch_get_main_queue(), ^{
		[NSApp stop:nil];
		// -[NSApplication stop:] only takes effect once another event is
		// processed, so a dummy event is posted to wake the loop up.
		NSEvent *event = [NSEvent otherEventWithType:NSEventTypeApplicationDefined
		                                   location:NSZeroPoint
		                              modifierFlags:0
		                                  timestamp:0
		                               windowNumber:0
		                                    context:nil
		                                    subtype:0
		                                      data1:0
		                                      data2:0];
		[NSApp postEvent:event atStart:NO];
	});
}

int dsw_menubar_visible(void) {
	if (g_controller == nil) {
		return 0;
	}
	return [g_controller isItemVisible] ? 1 : 0;
}

void dsw_menubar_selftest(void) {
	if (g_controller == nil) {
		return;
	}
	// Wait until the run loop is up, then invoke a menu action the way a click
	// does, so the Objective-C to Go callback path is exercised as well.
	dispatch_after(dispatch_time(DISPATCH_TIME_NOW, (int64_t)(0.5 * NSEC_PER_SEC)),
	               dispatch_get_main_queue(), ^{
		if (g_controller != nil) {
			[g_controller reloadConfig:nil];
		}
	});
}

void dsw_menubar_set_hotkey(const char *text) {
	NSString *value = text != NULL ? [NSString stringWithUTF8String:text] : @"";
	dispatch_async(dispatch_get_main_queue(), ^{
		if (g_controller != nil) {
			[g_controller setHotkeyText:value];
		}
	});
}

void dsw_menubar_set_restore(int enabled) {
	dispatch_async(dispatch_get_main_queue(), ^{
		if (g_controller != nil) {
			[g_controller setRestoreState:enabled != 0];
		}
	});
}

void dsw_menubar_set_config_path(const char *path) {
	NSString *value = path != NULL ? [NSString stringWithUTF8String:path] : @"";
	dispatch_async(dispatch_get_main_queue(), ^{
		if (g_controller != nil) {
			[g_controller setConfigPathText:value];
		}
	});
}

void dsw_menubar_set_tooltip(const char *text) {
	NSString *value = text != NULL ? [NSString stringWithUTF8String:text] : @"";
	dispatch_async(dispatch_get_main_queue(), ^{
		if (g_controller != nil) {
			[g_controller setTooltipText:value];
		}
	});
}

void dsw_menubar_flash(void) {
	dispatch_async(dispatch_get_main_queue(), ^{
		if (g_controller != nil) {
			[g_controller flash];
		}
	});
}
